package console

import (
	"context"
	"net/http"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

func (a *API) getState(w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, http.StatusOK, a.monitor.State())
}

func (a *API) streamState(w http.ResponseWriter, r *http.Request) error {
	stream := openStream(w)
	messages, unsubscribe := a.monitor.feed.Subscribe()
	defer unsubscribe()
	return stream.forward(a.untilClosed(r), messages)
}

func (a *API) stopNode(w http.ResponseWriter, r *http.Request) error {
	member, err := a.controlled(r)
	if err != nil {
		return err
	}
	if err := a.monitor.StopNode(member.ID); err != nil {
		return conflict(err.Error())
	}
	return writeJSON(w, http.StatusOK, a.monitor.State())
}

func (a *API) startNode(w http.ResponseWriter, r *http.Request) error {
	member, err := a.controlled(r)
	if err != nil {
		return err
	}
	if err := a.monitor.control.Start(member.ID); err != nil {
		return conflict(err.Error())
	}
	return writeJSON(w, http.StatusAccepted, a.monitor.State())
}

func (a *API) controlled(r *http.Request) (Member, error) {
	if a.monitor.control == nil {
		return Member{}, conflict("This console did not start the nodes, so it cannot stop or start them.")
	}
	return a.member(r)
}

func (a *API) member(r *http.Request) (Member, error) {
	member, known := a.monitor.Member(r.PathValue("node"))
	if !known {
		return Member{}, notFound("The console does not know this node.")
	}
	return member, nil
}

func (a *API) moveLeadership(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody[struct {
		NodeID string `json:"nodeId"`
	}](w, r)
	if err != nil {
		return err
	}
	resp, err := client.Call(r.Context(), a.admin, (*client.Client).Cluster, func(ctx context.Context, cluster pb.ClusterServiceClient) (*pb.TransferLeadershipResponse, error) {
		return cluster.TransferLeadership(ctx, &pb.TransferLeadershipRequest{TargetNodeID: body.NodeID})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]string{"leaderId": resp.NewLeaderID})
}

func (a *API) setWriter(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody[struct {
		Running bool `json:"running"`
	}](w, r)
	if err != nil {
		return err
	}
	if a.writer == nil {
		return conflict("The test writer is off for this cluster.")
	}
	if body.Running {
		a.writer.Start(a.life)
	} else {
		a.writer.Stop()
	}
	return writeJSON(w, http.StatusOK, a.writer.State())
}
