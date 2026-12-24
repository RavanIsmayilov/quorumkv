package grpcapi

import (
	"context"

	bolt "go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/kv"
	"quorumkv/internal/node"
	"quorumkv/internal/watch"
)

type KVServer struct {
	node *node.Node
}

func NewKVServer(n *node.Node) *KVServer {
	return &KVServer{node: n}
}

func (s *KVServer) identity(ctx context.Context) (*auth.Identity, error) {
	id := IdentityFromContext(ctx)
	if id == nil {
		return nil, status.Error(codes.Unauthenticated, "missing identity")
	}
	return id, nil
}

func (s *KVServer) authorize(ctx context.Context, ns string, perm auth.Permission) (*auth.Identity, error) {
	id, err := s.identity(ctx)
	if err != nil {
		return nil, err
	}
	if err := id.Require(perm); err != nil {
		return nil, toStatus(err)
	}
	if err := id.RequireNamespace(ns); err != nil {
		return nil, toStatus(err)
	}
	return id, nil
}

func (s *KVServer) Put(ctx context.Context, req *pb.PutRequest) (*pb.PutResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypePut, CommandID: requestID, Namespace: ns, Key: req.Key, Value: req.Value,
		ContentType: req.ContentType, TTLSeconds: req.TTLSeconds,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.PutResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	resp := &pb.PutResponse{Metadata: recordMetaToPB(res.Metadata)}
	if req.ReturnPrevious && res.Previous.Exists {
		resp.Previous = recordMetaToPB(res.Previous)
	}
	return resp, nil
}

func (s *KVServer) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	if _, err := s.authorize(ctx, ns, auth.PermRead); err != nil {
		return nil, err
	}
	statusInfo, hint, err := resolveConsistency(s.node, req.Consistency, s.node.Config().ReadConsistency.BoundedStalenessLimit, s.node.Config().RaftTimeouts.ApplyTimeout)
	if err != nil {
		return &pb.GetResponse{LeaderHint: hint}, toStatus(err)
	}
	resp := &pb.GetResponse{Status: statusInfo}
	err = s.node.DB().View(func(tx *bolt.Tx) error {
		rec, err := kv.Get(tx, ns, req.Key)
		if err != nil {
			return err
		}
		if rec.IsExpired(nowNano()) {
			return common.ErrNotFound
		}
		resp.Found = true
		resp.Value = rec.Value
		resp.Metadata = kvRecordToPB(rec, true)
		return nil
	})
	if err != nil {
		if err == common.ErrNotFound {
			return resp, nil
		}
		return nil, toStatus(err)
	}
	return resp, nil
}

func (s *KVServer) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypeDelete, Namespace: ns, Key: req.Key,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.DeleteResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	resp := &pb.DeleteResponse{Existed: res.Previous.Exists}
	if req.ReturnPrevious && res.Previous.Exists {
		resp.Previous = recordMetaToPB(res.Previous)
	}
	return resp, nil
}

func (s *KVServer) Exists(ctx context.Context, req *pb.ExistsRequest) (*pb.ExistsResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	if _, err := s.authorize(ctx, ns, auth.PermRead); err != nil {
		return nil, err
	}
	statusInfo, hint, err := resolveConsistency(s.node, req.Consistency, s.node.Config().ReadConsistency.BoundedStalenessLimit, s.node.Config().RaftTimeouts.ApplyTimeout)
	if err != nil {
		_ = hint
		return nil, toStatus(err)
	}
	resp := &pb.ExistsResponse{Status: statusInfo}
	err = s.node.DB().View(func(tx *bolt.Tx) error {
		rec, err := kv.Get(tx, ns, req.Key)
		if err != nil {
			return nil
		}
		resp.Exists = !rec.IsExpired(nowNano())
		return nil
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return resp, nil
}

func (s *KVServer) List(ctx context.Context, req *pb.ListRequest) (*pb.ListResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	if _, err := s.authorize(ctx, ns, auth.PermRead); err != nil {
		return nil, err
	}
	statusInfo, _, err := resolveConsistency(s.node, req.Consistency, s.node.Config().ReadConsistency.BoundedStalenessLimit, s.node.Config().RaftTimeouts.ApplyTimeout)
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.ListResponse{Status: statusInfo}
	limit := int(req.Limit)
	err = s.node.DB().View(func(tx *bolt.Tx) error {
		records, truncated, err := kv.List(tx, ns, req.Prefix, req.StartAfter, limit, nowNano())
		if err != nil {
			return err
		}
		resp.Truncated = truncated
		for _, r := range records {
			resp.Items = append(resp.Items, kvRecordToPB(r, true))
			resp.Values = append(resp.Values, r.Value)
		}
		return nil
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return resp, nil
}

func (s *KVServer) BatchGet(ctx context.Context, req *pb.BatchGetRequest) (*pb.BatchGetResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	if _, err := s.authorize(ctx, ns, auth.PermRead); err != nil {
		return nil, err
	}
	statusInfo, _, err := resolveConsistency(s.node, req.Consistency, s.node.Config().ReadConsistency.BoundedStalenessLimit, s.node.Config().RaftTimeouts.ApplyTimeout)
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.BatchGetResponse{Status: statusInfo}
	err = s.node.DB().View(func(tx *bolt.Tx) error {
		for _, key := range req.Keys {
			item := &pb.GetResponse{}
			rec, err := kv.Get(tx, ns, key)
			if err == nil && !rec.IsExpired(nowNano()) {
				item.Found = true
				item.Value = rec.Value
				item.Metadata = kvRecordToPB(rec, true)
			}
			resp.Items = append(resp.Items, item)
		}
		return nil
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return resp, nil
}

func (s *KVServer) BatchMutate(ctx context.Context, req *pb.BatchMutateRequest) (*pb.BatchMutateResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	if len(req.Ops) == 0 {
		return nil, status.Error(codes.InvalidArgument, "batch must contain at least one operation")
	}
	ops := make([]command.Op, 0, len(req.Ops))
	for _, op := range req.Ops {
		var t command.OpType
		switch op.Type {
		case pb.MutationPut:
			t = command.OpPut
		case pb.MutationDelete:
			t = command.OpDelete
		default:
			return nil, status.Error(codes.InvalidArgument, "unknown mutation op type")
		}
		ops = append(ops, command.Op{Type: t, Key: op.Key, Value: op.Value, ContentType: op.ContentType, TTLSeconds: op.TTLSeconds})
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypeBatchMutate, Namespace: ns, Ops: ops,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.BatchMutateResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	resp := &pb.BatchMutateResponse{TransactionRevision: res.TransactionRevision}
	for _, m := range res.Results {
		resp.Results = append(resp.Results, recordMetaToPB(m))
	}
	return resp, nil
}

func toCasCondition(c pb.CasCondition) command.CasCondition {
	switch c {
	case pb.CasNotExists:
		return command.CasNotExists
	case pb.CasValueHash:
		return command.CasValueHash
	case pb.CasModRevision:
		return command.CasModRevision
	case pb.CasValueEquals:
		return command.CasValueEquals
	default:
		return command.CasUnspecified
	}
}

func (s *KVServer) CompareAndSwap(ctx context.Context, req *pb.CompareAndSwapRequest) (*pb.CompareAndSwapResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypeCompareAndSwap, Namespace: ns, Key: req.Key, Value: req.NewValue, ContentType: req.ContentType,
		TTLSeconds: req.TTLSeconds, Condition: toCasCondition(req.Condition), ExpectedValue: req.ExpectedValue,
		ExpectedValueHash: req.ExpectedValueHash, ExpectedModRevision: req.ExpectedModRevision,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.CompareAndSwapResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.CompareAndSwapResponse{
		Succeeded: res.CasSucceeded, Current: recordMetaToPB(res.Metadata), NewRevision: res.NewRevision,
	}, nil
}

func (s *KVServer) CompareAndDelete(ctx context.Context, req *pb.CompareAndDeleteRequest) (*pb.CompareAndDeleteResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypeCompareAndDelete, Namespace: ns, Key: req.Key,
		Condition: toCasCondition(req.Condition), ExpectedValue: req.ExpectedValue,
		ExpectedValueHash: req.ExpectedValueHash, ExpectedModRevision: req.ExpectedModRevision,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.CompareAndDeleteResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.CompareAndDeleteResponse{Succeeded: res.CasSucceeded, Current: recordMetaToPB(res.Metadata)}, nil
}

func (s *KVServer) Increment(ctx context.Context, req *pb.IncrementRequest) (*pb.IncrementResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: command.TypeIncrement, Namespace: ns, Key: req.Key, Delta: req.Delta, TTLSeconds: req.TTLSeconds,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.IncrementResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.IncrementResponse{Value: res.IncrementValue, Metadata: recordMetaToPB(res.Metadata)}, nil
}

func (s *KVServer) TTL(ctx context.Context, req *pb.TtlRequest) (*pb.TtlResponse, error) {
	ns := nsOrDefault(s.node, req.Namespace)
	if req.Operation == pb.TTLOpGet {
		if _, err := s.authorize(ctx, ns, auth.PermRead); err != nil {
			return nil, err
		}
		resp := &pb.TtlResponse{}
		err := s.node.DB().View(func(tx *bolt.Tx) error {
			rec, err := kv.Get(tx, ns, req.Key)
			if err != nil {
				return err
			}
			if rec.HasTTL() {
				resp.HasTTL = true
				remaining := (rec.ExpireAtUnixNano - nowNano()) / 1_000_000_000
				if remaining < 0 {
					remaining = 0
				}
				resp.RemainingSeconds = remaining
			}
			resp.Metadata = kvRecordToPB(rec, true)
			return nil
		})
		if err != nil {
			return nil, toStatus(err)
		}
		return resp, nil
	}
	id, err := s.authorize(ctx, ns, auth.PermWrite)
	if err != nil {
		return nil, err
	}
	var cmdType command.Type
	switch req.Operation {
	case pb.TTLOpSet, pb.TTLOpUpdate:
		cmdType = command.TypeTTLSet
	case pb.TTLOpRemove:
		cmdType = command.TypeTTLRemove
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown ttl operation")
	}
	requestID, idemKey := requestIdentity(req.Meta)
	cmd := &command.Command{
		Type: cmdType, Namespace: ns, Key: req.Key, TTLSeconds: req.TTLSeconds,
		RequestID: requestID, IdempotencyKey: idemKey, ClientIdentity: id.TokenID, Timestamp: nowNano(),
	}
	res, err := s.node.ApplyCommandResult(cmd)
	if err != nil {
		return &pb.TtlResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.TtlResponse{HasTTL: res.HasTTL, Metadata: recordMetaToPB(res.Metadata)}, nil
}

func toWatchEventType(t watch.EventType) pb.WatchEventType {
	switch t {
	case watch.EventPut:
		return pb.WatchEventPut
	case watch.EventDelete:
		return pb.WatchEventDelete
	case watch.EventExpire:
		return pb.WatchEventExpire
	case watch.EventIncrement:
		return pb.WatchEventIncrement
	case watch.EventBatch:
		return pb.WatchEventBatch
	default:
		return pb.WatchEventUnspecified
	}
}

func (s *KVServer) Watch(req *pb.WatchRequest, stream pb.KeyValueService_WatchServer) error {
	ctx := stream.Context()
	ns := nsOrDefault(s.node, req.Namespace)
	if _, err := s.authorize(ctx, ns, auth.PermWatch); err != nil {
		return err
	}
	filter := watch.Filter{Namespace: ns, Key: req.Key, Prefix: req.Prefix, WholeNamespace: req.WholeNamespace}
	sub, replay, compactedAt, compacted := s.node.WatchRegistry().Subscribe(filter, req.StartRevision)
	s.reportWatchClients()
	defer func() {
		sub.Close()
		s.reportWatchClients()
	}()
	if compacted {
		return stream.Send(&pb.WatchResponse{CompactedRevision: compactedAt})
	}
	for _, e := range replay {
		if err := stream.Send(eventToPB(e, req.WithValues, req.WithPreviousValue)); err != nil {
			return err
		}
	}
	for {
		select {
		case <-ctx.Done():
			return status.Error(codes.Canceled, "watch stream cancelled")
		case e, ok := <-sub.Events():
			if !ok {
				return status.Error(codes.Unavailable, "watch stream disconnected: slow consumer")
			}
			if err := stream.Send(eventToPB(e, req.WithValues, req.WithPreviousValue)); err != nil {
				return err
			}
		}
	}
}

func (s *KVServer) reportWatchClients() {
	if m := s.node.Metrics(); m != nil {
		m.SetWatchClients(s.node.WatchRegistry().ClientCount())
	}
}

func eventToPB(e watch.Event, withValues, withPrevious bool) *pb.WatchResponse {
	ev := &pb.WatchEvent{
		Namespace: e.Namespace, Key: e.Key, Type: toWatchEventType(e.Type),
		Revision: e.Revision, TransactionRevision: e.TransactionRevision, ExpireAtUnixNano: e.ExpireAtUnixNano,
	}
	if withValues {
		ev.Value = e.Value
	}
	if withPrevious {
		ev.PreviousValue = e.PreviousValue
	}
	return &pb.WatchResponse{Event: ev}
}
