package console

import (
	"context"
	"net/http"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

type snapshotView struct {
	ID        string `json:"id"`
	Index     uint64 `json:"index"`
	Term      uint64 `json:"term"`
	Revision  uint64 `json:"revision"`
	CreatedAt int64  `json:"createdAt"`
	Bytes     int64  `json:"bytes"`
	Checksum  string `json:"checksum"`
}

type nodeSnapshots struct {
	NodeID    string         `json:"nodeId"`
	Running   bool           `json:"running"`
	Snapshots []snapshotView `json:"snapshots"`
}

type tokenView struct {
	ID          string   `json:"id"`
	Enabled     bool     `json:"enabled"`
	Namespaces  []string `json:"namespaces"`
	Permissions []string `json:"permissions"`
	CreatedAt   int64    `json:"createdAt"`
	ExpiresAt   int64    `json:"expiresAt"`
	RevokedAt   int64    `json:"revokedAt"`
}

func (a *API) listSnapshots(w http.ResponseWriter, r *http.Request) error {
	views := make([]nodeSnapshots, 0, len(a.monitor.members))
	for _, member := range a.monitor.members {
		view := nodeSnapshots{NodeID: member.ID, Snapshots: []snapshotView{}}
		resp, err := client.CallOn(r.Context(), a.admin, member.AdminAddress, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.ListSnapshotsResponse, error) {
			return snapshots.ListSnapshots(ctx, &pb.ListSnapshotsRequest{})
		})
		if err == nil {
			view.Running = true
			for _, info := range resp.Snapshots {
				view.Snapshots = append(view.Snapshots, toSnapshotView(info))
			}
		}
		views = append(views, view)
	}
	return writeJSON(w, http.StatusOK, views)
}

func (a *API) createSnapshot(w http.ResponseWriter, r *http.Request) error {
	member, err := a.member(r)
	if err != nil {
		return err
	}
	resp, err := client.CallOn(r.Context(), a.admin, member.AdminAddress, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.CreateSnapshotResponse, error) {
		return snapshots.CreateSnapshot(ctx, &pb.CreateSnapshotRequest{})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, toSnapshotView(resp.Info))
}

func (a *API) verifySnapshot(w http.ResponseWriter, r *http.Request) error {
	member, err := a.member(r)
	if err != nil {
		return err
	}
	resp, err := client.CallOn(r.Context(), a.admin, member.AdminAddress, (*client.Client).Snapshot, func(ctx context.Context, snapshots pb.SnapshotServiceClient) (*pb.VerifySnapshotResponse, error) {
		return snapshots.VerifySnapshot(ctx, &pb.VerifySnapshotRequest{ID: r.PathValue("snapshot")})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"valid": resp.Valid, "detail": resp.Detail})
}

func toSnapshotView(info *pb.SnapshotInfo) snapshotView {
	return snapshotView{
		ID: info.ID, Index: info.LastIndex, Term: info.LastTerm, Revision: info.GlobalRevision,
		CreatedAt: toMillis(info.CreatedUnixNano), Bytes: info.SizeBytes, Checksum: info.ChecksumSHA256,
	}
}

func (a *API) listTokens(w http.ResponseWriter, r *http.Request) error {
	resp, _, err := askAny(r.Context(), a, a.admin, adminAddress, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.ListTokensResponse, error) {
		return tokens.ListTokens(ctx, &pb.ListTokensRequest{})
	})
	if err != nil {
		return err
	}
	views := make([]tokenView, 0, len(resp.Tokens))
	for _, token := range resp.Tokens {
		views = append(views, tokenView{
			ID: token.TokenID, Enabled: token.Enabled,
			Namespaces: append([]string{}, token.Namespaces...), Permissions: append([]string{}, token.Permissions...),
			CreatedAt: toMillis(token.CreatedUnixNano), ExpiresAt: toMillis(token.ExpiresUnixNano), RevokedAt: toMillis(token.RevokedUnixNano),
		})
	}
	return writeJSON(w, http.StatusOK, views)
}

func (a *API) createToken(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody[struct {
		Namespaces  []string `json:"namespaces"`
		Permissions []string `json:"permissions"`
		TTLSeconds  int64    `json:"ttlSeconds"`
	}](w, r)
	if err != nil {
		return err
	}
	if len(body.Permissions) == 0 {
		return badRequest("Choose at least one permission.")
	}
	resp, err := client.Call(r.Context(), a.admin, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.CreateTokenResponse, error) {
		return tokens.CreateToken(ctx, &pb.CreateTokenRequest{Namespaces: body.Namespaces, Permissions: body.Permissions, TTLSeconds: body.TTLSeconds})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, map[string]string{"id": resp.TokenID, "value": resp.TokenValue})
}

func (a *API) revokeToken(w http.ResponseWriter, r *http.Request) error {
	if a.admin.TokenID() == r.PathValue("token") {
		return conflict("The console uses this token itself, so it cannot revoke it.")
	}
	_, err := client.Call(r.Context(), a.admin, (*client.Client).Auth, func(ctx context.Context, tokens pb.AuthServiceClient) (*pb.RevokeTokenResponse, error) {
		return tokens.RevokeToken(ctx, &pb.RevokeTokenRequest{TokenID: r.PathValue("token")})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"revoked": true})
}
