package kv

import (
	"encoding/json"
	"fmt"
)

type Record struct {
	Namespace        string `json:"namespace"`
	Key              []byte `json:"key"`
	Value            []byte `json:"value,omitempty"`
	Revision         uint64 `json:"revision"`
	CreateRevision   uint64 `json:"create_revision"`
	ModRevision      uint64 `json:"mod_revision"`
	ExpireAtUnixNano int64  `json:"expire_at_unix_nano,omitempty"`
	ContentType      string `json:"content_type,omitempty"`
	Tombstone        bool   `json:"tombstone,omitempty"`
}

func EncodeRecord(r *Record) ([]byte, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("kv: encode record: %w", err)
	}
	return data, nil
}

func DecodeRecord(data []byte) (*Record, error) {
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("kv: decode record: %w", err)
	}
	return &r, nil
}

func (r *Record) IsExpired(nowUnixNano int64) bool {
	return r.ExpireAtUnixNano > 0 && r.ExpireAtUnixNano <= nowUnixNano
}

func (r *Record) HasTTL() bool {
	return r.ExpireAtUnixNano > 0
}
