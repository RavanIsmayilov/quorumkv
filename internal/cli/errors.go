package cli

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	exitFailure            = 1
	exitUsage              = 2
	exitNotFound           = 3
	exitAlreadyExists      = 4
	exitUnauthorized       = 5
	exitUnavailable        = 6
	exitFailedPrecondition = 7
)

type codedError struct {
	code int
	text string
}

func (e *codedError) Error() string { return e.text }

func usageError(format string, args ...any) error {
	return &codedError{code: exitUsage, text: fmt.Sprintf(format, args...)}
}

func notFoundError(format string, args ...any) error {
	return &codedError{code: exitNotFound, text: fmt.Sprintf(format, args...)}
}

func preconditionError(format string, args ...any) error {
	return &codedError{code: exitFailedPrecondition, text: fmt.Sprintf(format, args...)}
}

func requireConfirm(confirmed bool, action string) error {
	if confirmed {
		return nil
	}
	return usageError("%s, pass --confirm to continue", action)
}

func ExitCode(err error) int {
	if coded, ok := errors.AsType[*codedError](err); ok {
		return coded.code
	}
	return exitCodeOf(status.Code(err))
}

func exitCodeOf(code codes.Code) int {
	switch code {
	case codes.InvalidArgument:
		return exitUsage
	case codes.NotFound:
		return exitNotFound
	case codes.AlreadyExists:
		return exitAlreadyExists
	case codes.Unauthenticated, codes.PermissionDenied:
		return exitUnauthorized
	case codes.Unavailable, codes.DeadlineExceeded:
		return exitUnavailable
	case codes.FailedPrecondition, codes.Aborted:
		return exitFailedPrecondition
	default:
		return exitFailure
	}
}

func Message(err error) string {
	if st, ok := status.FromError(err); ok {
		return st.Message()
	}
	return err.Error()
}
