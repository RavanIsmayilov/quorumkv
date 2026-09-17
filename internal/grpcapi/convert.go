package grpcapi

import (
	"time"

	"quorumkv/internal/command"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/kv"
	"quorumkv/internal/node"
)

func nsOrDefault(n *node.Node, ns string) string {
	if ns == "" {
		return n.Config().NamespaceLimits.DefaultNamespace
	}
	return ns
}

func recordMetaToPB(m command.RecordMeta) *pb.RecordMetadata {
	return &pb.RecordMetadata{
		Namespace:        m.Namespace,
		Key:              m.Key,
		Revision:         m.Revision,
		CreateRevision:   m.CreateRevision,
		ModRevision:      m.ModRevision,
		ExpireAtUnixNano: m.ExpireAtUnixNano,
		ContentType:      m.ContentType,
		Tombstone:        m.Tombstone,
		Exists:           m.Exists,
	}
}

func kvRecordToPB(r *kv.Record, exists bool) *pb.RecordMetadata {
	if r == nil {
		return &pb.RecordMetadata{Exists: exists}
	}
	return &pb.RecordMetadata{
		Namespace:        r.Namespace,
		Key:              r.Key,
		Revision:         r.Revision,
		CreateRevision:   r.CreateRevision,
		ModRevision:      r.ModRevision,
		ExpireAtUnixNano: r.ExpireAtUnixNano,
		ContentType:      r.ContentType,
		Tombstone:        r.Tombstone,
		Exists:           exists,
	}
}

func requestIdentity(meta *pb.RequestMeta) (requestID, idempotencyKey string) {
	if meta == nil {
		return "", ""
	}
	return meta.RequestID, meta.IdempotencyKey
}

func nowNano() int64 {
	return time.Now().UnixNano()
}
