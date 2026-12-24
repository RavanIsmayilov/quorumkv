package client

import (
	"context"

	"github.com/google/uuid"

	"quorumkv/internal/grpcapi/pb"
)

type Stub[S any] func(c *Client, address string) (S, error)

func Call[S, R any](ctx context.Context, c *Client, open Stub[S], request func(ctx context.Context, service S) (R, error)) (R, error) {
	var response R
	err := c.WithLeaderRetry(ctx, func(ctx context.Context, address string) error {
		service, err := open(c, address)
		if err != nil {
			return err
		}
		response, err = request(ctx, service)
		return err
	})
	return response, err
}

func CallOn[S, R any](ctx context.Context, c *Client, address string, open Stub[S], request func(ctx context.Context, service S) (R, error)) (R, error) {
	var response R
	err := c.attempt(ctx, address, func(ctx context.Context, address string) error {
		service, err := open(c, address)
		if err != nil {
			return err
		}
		response, err = request(ctx, service)
		return err
	})
	return response, err
}

func WriteMeta() *pb.RequestMeta {
	return &pb.RequestMeta{RequestID: uuid.NewString(), IdempotencyKey: uuid.NewString()}
}
