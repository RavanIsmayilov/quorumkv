package console

import (
	"context"
	"net/http"
	"time"

	"quorumkv/internal/grpcapi/pb"
)

const (
	replayedChanges = 40
	watchRetryPause = 300 * time.Millisecond
)

var changeKinds = map[pb.WatchEventType]string{
	pb.WatchEventPut:       "put",
	pb.WatchEventDelete:    "delete",
	pb.WatchEventExpire:    "expire",
	pb.WatchEventIncrement: "increment",
	pb.WatchEventBatch:     "batch",
}

type change struct {
	Revision uint64 `json:"revision"`
	Kind     string `json:"kind"`
	Key      string `json:"key"`
	Value    string `json:"value"`
	Binary   bool   `json:"binary"`
}

type watchSource struct {
	NodeID string `json:"nodeId"`
}

func (a *API) streamChanges(w http.ResponseWriter, r *http.Request) error {
	ctx := a.untilClosed(r)
	stream := openStream(w)
	prefix := r.URL.Query().Get("prefix")
	request := &pb.WatchRequest{
		Namespace: r.PathValue("namespace"), Prefix: []byte(prefix), WholeNamespace: prefix == "",
		StartRevision: a.replayFrom(ctx), WithValues: true,
	}
	for ctx.Err() == nil {
		for _, member := range a.monitor.RunningMembers() {
			if !a.follow(ctx, stream, member, request) {
				return nil
			}
		}
		if stream.sendJSON("source", watchSource{}) != nil {
			return nil
		}
		sleep(ctx, watchRetryPause)
	}
	return nil
}

func (a *API) replayFrom(ctx context.Context) uint64 {
	for _, member := range a.monitor.RunningMembers() {
		service, err := a.admin.Cluster(member.AdminAddress)
		if err != nil {
			continue
		}
		status, err := service.NodeStatus(a.admin.Authorize(ctx), &pb.NodeStatusRequest{})
		if err != nil {
			continue
		}
		return max(1, status.Revision-min(status.Revision, replayedChanges))
	}
	return 0
}

func (a *API) follow(ctx context.Context, stream *eventStream, member Member, request *pb.WatchRequest) (keepGoing bool) {
	service, err := a.kv.KV(member.ClientAddress)
	if err != nil {
		return true
	}
	ctx, cancel := context.WithCancel(a.kv.Authorize(ctx))
	defer cancel()
	changes, err := service.Watch(ctx, request)
	if err != nil {
		return true
	}
	if stream.sendJSON("source", watchSource{NodeID: member.ID}) != nil {
		return false
	}
	for {
		response, err := changes.Recv()
		if err != nil {
			return true
		}
		if response.CompactedRevision > 0 {
			request.StartRevision = response.CompactedRevision
			continue
		}
		request.StartRevision = response.Event.Revision
		if stream.sendJSON("change", toChange(response.Event)) != nil {
			return false
		}
	}
}

func toChange(event *pb.WatchEvent) change {
	text, binary := asText(event.Value)
	return change{Revision: event.Revision, Kind: changeKinds[event.Type], Key: string(event.Key), Value: text, Binary: binary}
}
