package drivesync

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drive"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

type transfer struct {
	wallpaper.Output
	parent, state string
	size          int64
	remote        drive.File
}

func (t transfer) open() (*os.File, error) {
	info, err := os.Lstat(t.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != t.size {
		return nil, errors.New("unsafe or changed output")
	}
	f, err := os.Open(t.Path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	_, err = io.Copy(h, io.LimitReader(f, t.size+1))
	if err != nil || fmt.Sprintf("%x", h.Sum(nil)) != t.SHA256 {
		f.Close()
		return nil, errors.New("output changed")
	}
	return f, nil
}

func (s Sync) Push(ctx context.Context, source, key string, groups []string) error {
	dir, err := s.workspace()
	if err != nil {
		return err
	}
	if err = s.claims(dir, false); err != nil {
		return err
	}
	folders := map[string]string{"Wallpapers": s.Map.Wallpapers, "Previews": s.Map.Previews, "Marketing": s.Map.Marketing, "Distribution": s.Map.Distribution}
	selected := map[string]bool{}
	for _, group := range groups {
		if folders[group] == "" || selected[group] {
			return errors.New("select distinct approved output groups")
		}
		selected[group] = true
	}
	if len(selected) == 0 {
		return errors.New("explicit output selection required")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	outputs, err := wallpaper.Approved(s.Data, source, key, s.Map.Identity)
	if err != nil {
		return err
	}
	allowed := map[string]string{}
	for _, o := range outputs {
		allowed[o.Name] = o.Group
	}
	archive := regexp.MustCompile("^" + s.Map.ID + `-[0-9a-f]{64}\.zip$`)
	listings := map[string]map[string]drive.File{}
	var plan []transfer
	for _, o := range outputs {
		if !selected[o.Group] {
			continue
		}
		parent := folders[o.Group]
		if listings[parent] == nil {
			listings[parent], err = s.list(ctx, parent)
			if err != nil {
				return err
			}
			for name := range listings[parent] {
				if allowed[name] != o.Group && !(o.Group == "Distribution" && archive.MatchString(name)) {
					return fmt.Errorf("foreign file in %s", o.Group)
				}
			}
		}
		st, err := os.Lstat(o.Path)
		if err != nil {
			return err
		}
		t := transfer{Output: o, parent: parent, size: st.Size(), state: filepath.Join(dir, "sent-"+sum([]byte(parent+":"+o.Name)))}
		for name, r := range listings[parent] {
			if !strings.EqualFold(name, o.Name) {
				continue
			}
			if name != o.Name || r.SHA != o.SHA256 || r.Size != t.size {
				return fmt.Errorf("remote conflict %s", o.Name)
			}
			t.remote = r
		}
		data, _ := json.Marshal(t.remote)
		if err = record(t.state, data, false); err != nil {
			return fmt.Errorf("remote identity changed for %s", o.Name)
		}
		action := "create"
		if t.remote.ID != "" {
			action = "unchanged"
		}
		fmt.Fprintln(s.Out, action, o.Group, o.Name)
		plan = append(plan, t)
	}
	if s.Dry {
		return nil
	}
	if err = s.begin(dir); err != nil {
		return err
	}
	for _, t := range plan {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if t.remote.ID == "" {
			// Narrow the list/create race. Drive has no unique-name constraint.
			now, err := s.list(ctx, t.parent)
			if err != nil {
				return err
			}
			for name := range now {
				if strings.EqualFold(name, t.Name) {
					return fmt.Errorf("concurrent change %s", t.Name)
				}
			}
			f, err := t.open()
			if err != nil {
				return err
			}
			r, err := s.API.Create(ctx, t.parent, t.Name, f, t.size, t.SHA256)
			f.Close()
			if err != nil {
				return err
			}
			after, err := s.list(ctx, t.parent)
			if err != nil {
				return err
			}
			if r.ID == "" || r.Name != t.Name || r.SHA != t.SHA256 || r.Size != t.size || after[t.Name] != r {
				return fmt.Errorf("verify remote result %s before retry", t.Name)
			}
			t.remote = r
		}
		data, _ := json.Marshal(t.remote)
		if err = record(t.state, data, true); err != nil {
			return err
		}
	}
	return nil
}
