package grpcapi

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"quorumkv/internal/common"
)

func toStatus(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, common.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, common.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, common.ErrConflict), errors.Is(err, common.ErrIdempotencyConflict):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, common.ErrCasMismatch):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, common.ErrNotLeader):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, common.ErrNoLeader), errors.Is(err, common.ErrQuorumUnavailable), errors.Is(err, common.ErrUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, common.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, common.ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, common.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, common.ErrResourceExhausted):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, common.ErrNamespaceNotEmpty):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, common.ErrStalenessBound):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, common.ErrLastVoter), errors.Is(err, common.ErrUnsafeMembership), errors.Is(err, common.ErrMembershipInProgress):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
