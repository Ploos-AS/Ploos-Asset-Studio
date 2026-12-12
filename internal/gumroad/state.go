package gumroad

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/collection"
)

type receipt struct {
	At               time.Time
	Action, Snapshot string
}
type state struct {
	Account, Product, Pending, Approval, Attestation string
	Receipts                                         []receipt
}
type store struct {
	dir, path string
	lock      *os.File
	state
}

// Serialize write intents across collections sharing a data root. A pending
// intent survives a crash or a lost response. Never replay it automatically.
func open(base string, c Config, write bool) (*store, error) {
	dir, err := collection.Private(base, write, "gumroad")
	s := &store{dir: dir}
	if !write && os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, errors.New("private distribution directory required")
	}
	if write {
		s.lock, err = os.Open(dir)
		if err != nil {
			return nil, err
		}
		if syscall.Flock(int(s.lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
			s.close()
			return nil, errors.New("another distribution action is running")
		}
	}
	s.path = filepath.Join(dir, c.identity().Namespace()+".json")
	info, err := os.Lstat(s.path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4<<20 {
		s.close()
		return nil, errors.New("unsafe distribution state")
	}
	b, err := os.ReadFile(s.path)
	if err != nil || json.Unmarshal(b, &s.state) != nil || s.Account != c.Account || s.Product != "" && (!identifier.MatchString(s.Product) || c.Product != "" && c.Product != s.Product) {
		s.close()
		return nil, mismatch
	}
	return s, nil
}
func (s *store) close() {
	if s.lock != nil {
		s.lock.Close()
	}
}
func (s *store) save(action, key string) error {
	s.Receipts = append(s.Receipts, receipt{time.Now().UTC(), action, key})
	data, err := json.Marshal(s.state)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, ".receipt-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), s.path); err != nil {
		return err
	}
	return s.lock.Sync()
}
func (s *store) claim(c Config, id string) error {
	if !identifier.MatchString(id) || id == pilotID && c.Collection != pilot || c.Collection == pilot && id != pilotID {
		return mismatch
	}
	path := filepath.Join(s.dir, "binding-"+fingerprint([]string{c.Account, id}))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(err) {
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 128 {
			return mismatch
		}
		b, e := os.ReadFile(path)
		if e != nil || string(b) != c.identity().Namespace() {
			return mismatch
		}
	} else if err != nil {
		return err
	} else {
		defer f.Close()
		if _, err = f.WriteString(c.identity().Namespace()); err != nil {
			return err
		}
		if err = f.Sync(); err != nil {
			return err
		}
	}
	s.Account = c.Account
	s.Product = id
	return nil
}
