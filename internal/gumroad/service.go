package gumroad

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

type Command struct {
	Action, Base, Source, Confirm string
	Config                        Config
	Dry                           bool
	Out                           io.Writer
	Provider                      Provider
}

var manual = errors.New("manual handoff required, no provider action performed")
var conflict = errors.New("remote draft changed or already contains content, inspect before continuing")
var pending = errors.New("unresolved write, inspect status and reconcile before retrying")

func (cmd Command) Run(ctx context.Context) error {
	c, p, action := cmd.Config, cmd.Provider, cmd.Action
	if c.validate() != nil || cmd.Base == "" || cmd.Out == nil {
		return invalid
	}
	identity, legacyID, err := wallpaper.DistributionIdentity(cmd.Source)
	if err != nil || identity != c.identity() || legacyID != "" && legacyID != c.Product {
		return mismatch
	}
	write := false
	switch action {
	case "artifacts":
		a, err := resolve(cmd.Base, cmd.Source, c)
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.Out).Encode(a.release)
	case "handoff":
		a, err := resolve(cmd.Base, cmd.Source, c)
		if err != nil {
			return err
		}
		if c.Product == "" || a.release != c.Release {
			return invalid
		}
		return cmd.checklist()
	case "status", "plan", "verify":
	case "bind", "create", "update", "delivery", "cover", "attest", "approve", "publish", "reconcile":
		write = true
	default:
		return errors.New("unknown Gumroad action")
	}
	if p == nil {
		return errors.New("provider required")
	}
	caps := p.Capabilities()
	// Never create local state during planning, including a missing data root.
	commit := write && !cmd.Dry
	if commit && cmd.Confirm == "" {
		return errors.New("preview this action with --dry-run and confirm its digest")
	}
	s, err := open(cmd.Base, c, commit)
	if err != nil {
		return err
	}
	defer s.close()
	account, err := p.Account(ctx)
	if err != nil {
		return remoteError
	}
	if account.ID != c.Account {
		return mismatch
	}
	id := s.Product
	if id == "" {
		id = c.Product
	}
	var r Snapshot
	if id != "" {
		r, err = p.Get(ctx, id)
		if err != nil {
			return remoteError
		}
		if r.ID != id || id == pilotID && r.URL != pilotURL {
			return mismatch
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fmt.Fprintf(cmd.Out, "bound=%t published=%t metadata_match=%t deliveries=%d covers=%d pending=%t readiness_supported=%t integrity_supported=%t\n", s.Product != "", r.Published, match(r, c), r.Files, r.Covers, s.Pending != "", caps.Readiness, caps.Integrity)
	if action == "status" || action == "plan" {
		if s.Pending != "" {
			fmt.Fprintln(cmd.Out, "pending action", s.Pending)
		}

		if id != "" {
			fmt.Fprintf(cmd.Out, "title_match=%t description_match=%t summary_match=%t category_match=%t tags_match=%t price_match=%t currency_match=%t fixed=%t\n", r.Title == c.Title, r.Description == c.Description, r.Summary == c.Summary, r.Category == c.Category, reflect.DeepEqual(r.Tags, c.Tags), r.Price == c.Price, r.Currency == c.Currency, !r.Variable)
		}

		fmt.Fprintf(cmd.Out, "create=%t update=%t delivery=%t cover=%t publish=%t\n", caps.Create, caps.Update, caps.Delivery, caps.Cover, caps.Publish)
		if action == "status" || c.Release.Digest == "" {
			return nil
		}
	}
	if s.Pending == "create" && action == "reconcile" && s.Product == "" {
		return errors.New("inspect account and explicitly bind the created draft")
	}
	if s.Pending != "" && action != "reconcile" && action != "bind" {
		return pending
	}
	if action == "create" {
		if id != "" || c.Collection == pilot {
			return errors.New("product specified or already bound, use bind")
		}
		if !caps.Create {
			return cmd.checklist()
		}
		list, e := p.Products(ctx)
		if e != nil {
			return remoteError
		}
		for _, v := range list {
			if strings.EqualFold(strings.TrimSpace(v.Title), strings.TrimSpace(c.Title)) {
				return errors.New("matching product exists, bind explicitly")
			}
		}
	} else if id == "" {
		return errors.New("explicit product ID required")
	}
	if action == "bind" {
		if s.Pending != "" && s.Pending != "create" {
			return pending
		}
		if r.Published || r.Title != c.Title {
			return conflict
		}
	} else if action != "create" && s.Product == "" {
		return errors.New("bind the product first")
	}
	if r.Published && action != "verify" && action != "reconcile" && action != "plan" {
		return errors.New("published product is read-only")
	}
	if action == "reconcile" && s.Pending == "" {
		return errors.New("no pending operation")
	}
	if action == "update" && !caps.Update {
		return cmd.checklist()
	}
	var a assets
	switch action {
	case "delivery", "cover", "verify", "attest", "approve", "publish", "plan":
		a, err = resolve(cmd.Base, cmd.Source, c)
		if err != nil {
			return err
		}
		if a.release != c.Release {
			return errors.New("release references differ, inspect artifacts")
		}

		if !match(r, c) {
			return errors.New("metadata or fixed price mismatch")
		}
	}
	verified := caps.Integrity && r.Files == 1 && r.Covers == 1 && r.ZIP == c.Release.ZIP && r.Cover == c.Release.Cover
	snapshot := fingerprint([]any{c, account, r, caps})
	if action == "verify" || action == "plan" {
		fmt.Fprintf(cmd.Out, "provider_verified=%t operator_attested=%t approval_current=%t\n", verified, s.Attestation == snapshot, s.Approval == snapshot)
		if action == "plan" {
			return nil
		}
		if !verified {
			return cmd.checklist()
		}
		return nil
	}
	switch action {
	case "delivery", "cover":
		cover := action == "cover"
		count, actual, want, can := r.Files, r.ZIP, c.Release.ZIP, caps.Delivery
		if cover {
			count, actual, want, can = r.Covers, r.Cover, c.Release.Cover, caps.Cover
		}
		if count == 1 && actual == want && caps.Integrity {
			fmt.Fprintln(cmd.Out, "already verified")
			return nil
		}
		if !can {
			return cmd.checklist()
		}
		if count != 0 {
			return conflict
		}
	case "attest":
		if r.Files != 1 || r.Covers != 1 {
			return conflict
		}
	case "approve", "publish":
		if !caps.Publish || !caps.Readiness || !caps.Integrity {
			return cmd.checklist()
		}
		if !account.Ready || !verified {
			return errors.New("selling readiness or content evidence missing")
		}
		if action == "publish" && s.Approval != snapshot {
			return errors.New("fresh separate publication approval required")
		}
	}
	intent := fingerprint([]string{action, snapshot, s.Pending, s.Product, s.Approval})
	if cmd.Dry {
		fmt.Fprintln(cmd.Out, "confirm", intent)
		return nil
	}
	if cmd.Confirm != intent {
		return errors.New("confirmation stale or wrong action")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.Account = c.Account
	switch action {
	case "bind":
		if err = s.claim(c, id); err != nil {
			return err
		}
		s.Pending = ""
		s.Approval = ""
		return s.save("bound", snapshot)
	case "reconcile":
		s.Approval = ""
		s.Pending = ""
		return s.save("operator-reconciled", snapshot)
	case "attest":
		s.Attestation = snapshot
		return s.save("operator-attested-only", snapshot)
	case "approve":
		s.Approval = snapshot
		return s.save("publication-approved", snapshot)
	case "update":
		if match(r, c) {
			fmt.Fprintln(cmd.Out, "metadata already matches")
			return nil
		}
	}
	// Rendering may take minutes. Check again immediately before a remote write.
	current, e := p.Account(ctx)
	if e != nil || current != account {
		return mismatch
	}
	if id != "" {
		latest, e := p.Get(ctx, id)
		if e != nil || !reflect.DeepEqual(latest, r) || latest.Published {
			return conflict
		}
	}
	s.Approval = ""
	s.Pending = action
	if err = s.save("pending-"+action, snapshot); err != nil {
		return err
	}
	switch action {
	case "create":
		id, err = p.Create(ctx, c.Listing)
		if err == nil {
			if err = s.claim(c, id); err != nil {
				return err
			}
			if err = s.save("created-id", snapshot); err != nil {
				return err
			}
		}
	case "update":
		err = p.Update(ctx, id, c.Listing)
	case "delivery":
		err = transfer(ctx, p, id, action, a.zip)
	case "cover":
		err = transfer(ctx, p, id, action, a.cover)
	case "publish":
		err = p.Publish(ctx, id)
	}
	if err != nil {
		return remoteError
	}
	after, err := p.Get(ctx, id)
	if err != nil || after.ID != id || after.Published != (action == "publish") || !match(after, c) || id == pilotID && after.URL != pilotURL {
		return pending
	}
	if action == "delivery" && !caps.Integrity {
		info, e := os.Lstat(a.zip.Path)
		if e != nil || after.FileSize != info.Size() || after.ZIP.Name != a.release.ZIP.Name {
			return pending
		}
	}
	if action == "delivery" && (after.Files != 1 || caps.Integrity && after.ZIP != c.Release.ZIP) || action == "cover" && (after.Covers != 1 || caps.Integrity && after.Cover != c.Release.Cover) {
		return pending
	}
	if action == "publish" && (after.Files != 1 || after.Covers != 1 || after.ZIP != c.Release.ZIP || after.Cover != c.Release.Cover) {
		return pending
	}
	s.Pending = ""
	if err = s.save(action+"-observed", fingerprint(after)); err != nil {
		return err
	}
	if action == "create" {
		fmt.Fprintln(cmd.Out, "bound product", id)
	}
	if (action == "delivery" || action == "cover") && !caps.Integrity {
		fmt.Fprintln(cmd.Out, "presence only, verify manually")
	}
	return nil
}

func match(r Snapshot, c Config) bool { return !r.Variable && reflect.DeepEqual(r.Listing, c.Listing) }
func (cmd Command) checklist() error {
	fmt.Fprintln(cmd.Out, "Manual checklist: verify seller, draft ID and unpublished state. Compare title, description, summary, category, tags, fixed price and currency. Check selling readiness. Inspect existing content before attaching only the approved ZIP and promotional cover. Download and compare SHA-256, visually inspect the cover and record a separate attestation. Obtain explicit human authorization before publishing in the editor. Recheck status afterward.")
	if cmd.Config.Release.Digest != "" {
		fmt.Fprintln(cmd.Out, "delivery", cmd.Config.Release.ZIP.Name, cmd.Config.Release.ZIP.SHA, "cover", cmd.Config.Release.Cover.Name, cmd.Config.Release.Cover.SHA)
	}
	if cmd.Action == "handoff" {
		return nil
	}
	return manual
}
