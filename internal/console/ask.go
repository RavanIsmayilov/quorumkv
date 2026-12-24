package console

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"quorumkv/internal/client"
)

func clientAddress(member Member) string { return member.ClientAddress }

func adminAddress(member Member) string { return member.AdminAddress }

func askAny[S, R any](ctx context.Context, a *API, c *client.Client, address func(Member) string, open client.Stub[S], request func(ctx context.Context, service S) (R, error)) (R, Member, error) {
	var none R
	err := status.Error(codes.Unavailable, "no node is running")
	for _, member := range a.monitor.RunningMembers() {
		var response R
		response, err = client.CallOn(ctx, c, address(member), open, request)
		if err == nil {
			return response, member, nil
		}
		if status.Code(err) != codes.Unavailable {
			break
		}
	}
	return none, Member{}, err
}
