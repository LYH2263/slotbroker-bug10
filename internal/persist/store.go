package persist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type LeaseRecord struct {
	ID         string    `json:"id"`
	Pool       string    `json:"pool"`
	SlotID     string    `json:"slot_id"`
	Holder     string    `json:"holder"`
	AcquiredAt time.Time `json:"acquired_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	RenewCount int       `json:"renew_count"`
}

type Store interface {
	PutLease(LeaseRecord) error
	Close() error
}

type dirStore struct{ root string }

func OpenDir(root string) (Store, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &dirStore{root: root}, nil
}

func (d *dirStore) PutLease(l LeaseRecord) error {
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	name := filepath.Join(d.root, "lease-"+l.ID+".json")
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

func (d *dirStore) Close() error { return nil }
