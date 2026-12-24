package client

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxRetryRounds = 15
	attemptTimeout = 6 * time.Second
	roundPause     = 500 * time.Millisecond
)

func IsRetryable(err error) bool {
	st, ok := status.FromError(err)
	if err == nil || !ok {
		return false
	}
	switch st.Code() {
	case codes.Unavailable:
		return true
	case codes.FailedPrecondition:
		message := strings.ToLower(st.Message())
		return strings.Contains(message, "not leader") || strings.Contains(message, "no leader")
	default:
		return false
	}
}

func (c *Client) WithLeaderRetry(ctx context.Context, call func(ctx context.Context, address string) error) error {
	var lastErr error
	for round := range maxRetryRounds {
		if round > 0 && !pause(ctx, roundPause) {
			break
		}
		for _, address := range c.opts.Addresses {
			lastErr = c.attempt(ctx, address, call)
			if lastErr == nil || !(IsRetryable(lastErr) || attemptTimedOut(ctx, lastErr)) {
				return lastErr
			}
		}
	}
	return fmt.Errorf("no leader answered on %s: %w", strings.Join(c.opts.Addresses, ", "), lastErr)
}

func (c *Client) attempt(ctx context.Context, address string, call func(ctx context.Context, address string) error) error {
	ctx, cancel := context.WithTimeout(c.Authorize(ctx), attemptTimeout)
	defer cancel()
	return call(ctx, address)
}

func attemptTimedOut(ctx context.Context, err error) bool {
	return ctx.Err() == nil && status.Code(err) == codes.DeadlineExceeded
}

func pause(ctx context.Context, duration time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(duration):
		return true
	}
}
