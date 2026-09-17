package namespace

import (
	"encoding/json"
	"fmt"
	"regexp"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/common"
	"quorumkv/internal/storage"
)

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,127}$`)

const DefaultNamespace = "default"

type Quota struct {
	MaxKeys      int64 `json:"max_keys"`
	MaxBytes     int64 `json:"max_bytes"`
	MaxKeySize   int64 `json:"max_key_size"`
	MaxValueSize int64 `json:"max_value_size"`
}

type Info struct {
	Name           string `json:"name"`
	Quota          Quota  `json:"quota"`
	KeyCount       int64  `json:"key_count"`
	StoredBytes    int64  `json:"stored_bytes"`
	CreateRevision uint64 `json:"create_revision"`
}

func ValidateName(name string, maxLen int) error {
	if len(name) == 0 || len(name) > maxLen {
		return fmt.Errorf("%w: namespace name length must be 1..%d", common.ErrInvalidArgument, maxLen)
	}
	if !nameRE.MatchString(name) {
		return fmt.Errorf("%w: namespace name %q is invalid", common.ErrInvalidArgument, name)
	}
	return nil
}

func encode(info *Info) ([]byte, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return nil, fmt.Errorf("namespace: encode: %w", err)
	}
	return data, nil
}

func decode(data []byte) (*Info, error) {
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("namespace: decode: %w", err)
	}
	return &info, nil
}

func Get(tx *bolt.Tx, name string) (*Info, error) {
	raw := tx.Bucket(storage.BucketNamespaces).Get([]byte(name))
	if raw == nil {
		return nil, common.ErrNotFound
	}
	return decode(raw)
}

func List(tx *bolt.Tx) ([]*Info, error) {
	b := tx.Bucket(storage.BucketNamespaces)
	var out []*Info
	c := b.Cursor()
	for k, v := c.First(); k != nil; k, v = c.Next() {
		info, err := decode(v)
		if err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, nil
}

func Create(tx *bolt.Tx, name string, quota Quota, revision uint64) (*Info, error) {
	b := tx.Bucket(storage.BucketNamespaces)
	if raw := b.Get([]byte(name)); raw != nil {
		return nil, common.ErrAlreadyExists
	}
	info := &Info{Name: name, Quota: quota, CreateRevision: revision}
	data, err := encode(info)
	if err != nil {
		return nil, err
	}
	if err := b.Put([]byte(name), data); err != nil {
		return nil, err
	}
	return info, nil
}

func EnsureDefault(tx *bolt.Tx, defaultLimits Quota, revision uint64) error {
	b := tx.Bucket(storage.BucketNamespaces)
	if raw := b.Get([]byte(DefaultNamespace)); raw != nil {
		return nil
	}
	_, err := Create(tx, DefaultNamespace, defaultLimits, revision)
	return err
}

func Delete(tx *bolt.Tx, name string, force bool) error {
	if name == DefaultNamespace {
		return fmt.Errorf("%w: cannot delete default namespace", common.ErrInvalidArgument)
	}
	info, err := Get(tx, name)
	if err != nil {
		return err
	}
	if info.KeyCount > 0 && !force {
		return common.ErrNamespaceNotEmpty
	}
	if info.KeyCount > 0 && force {
		c := tx.Bucket(storage.BucketRecords).Cursor()
		base := common.NamespaceKey(name, nil)
		var toDelete [][]byte
		for k, _ := c.Seek(base); k != nil; k, _ = c.Next() {
			if !common.HasPrefix(k, base) {
				break
			}
			toDelete = append(toDelete, append([]byte{}, k...))
		}
		rb := tx.Bucket(storage.BucketRecords)
		for _, k := range toDelete {
			if err := rb.Delete(k); err != nil {
				return err
			}
		}
	}
	return tx.Bucket(storage.BucketNamespaces).Delete([]byte(name))
}

func ApplyDelta(tx *bolt.Tx, name string, keyDelta, byteDelta int64) (*Info, error) {
	info, err := Get(tx, name)
	if err != nil {
		return nil, err
	}
	info.KeyCount += keyDelta
	info.StoredBytes += byteDelta
	if info.KeyCount < 0 {
		info.KeyCount = 0
	}
	if info.StoredBytes < 0 {
		info.StoredBytes = 0
	}
	data, err := encode(info)
	if err != nil {
		return nil, err
	}
	return info, tx.Bucket(storage.BucketNamespaces).Put([]byte(name), data)
}

func CheckQuota(info *Info, keyDelta, byteDelta int64) error {
	if info.Quota.MaxKeys > 0 && info.KeyCount+keyDelta > info.Quota.MaxKeys {
		return fmt.Errorf("%w: namespace %q key quota exceeded", common.ErrResourceExhausted, info.Name)
	}
	if info.Quota.MaxBytes > 0 && info.StoredBytes+byteDelta > info.Quota.MaxBytes {
		return fmt.Errorf("%w: namespace %q byte quota exceeded", common.ErrResourceExhausted, info.Name)
	}
	return nil
}
