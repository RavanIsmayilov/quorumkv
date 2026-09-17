package client

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	switch st.Code() {
	case codes.Unavailable:
		return true
	case codes.FailedPrecondition:
		msg := strings.ToLower(st.Message())
		return strings.Contains(msg, "not leader") || strings.Contains(msg, "no leader")
	default:
		return false
	}
}

func (c *Client) WithLeaderRetry(ctx context.Context, fn func(ctx context.Context, address string) error) error {
	addresses := c.opts.Addresses
	if len(addresses) == 0 {
		return fmt.Errorf("client: no server addresses configured")
	}
	attempts := len(addresses)
	if attempts > maxRedirectAttempts {
		attempts = maxRedirectAttempts
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		address := addresses[i%len(addresses)]
		err := fn(c.authContext(ctx), address)
		if err == nil {
			return nil
		}
		lastErr = err
		if !IsRetryable(err) {
			return err
		}
	}
	return fmt.Errorf("client: exhausted %d leader-redirect attempts: %w", attempts, lastErr)
}
