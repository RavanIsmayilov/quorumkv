package common

import "errors"

var (
	ErrNotFound             = errors.New("quorumkv: not found")
	ErrAlreadyExists        = errors.New("quorumkv: already exists")
	ErrConflict             = errors.New("quorumkv: conflict")
	ErrCasMismatch          = errors.New("quorumkv: compare-and-swap condition not met")
	ErrNotLeader            = errors.New("quorumkv: not leader")
	ErrNoLeader             = errors.New("quorumkv: no leader")
	ErrQuorumUnavailable    = errors.New("quorumkv: quorum unavailable")
	ErrUnavailable          = errors.New("quorumkv: unavailable")
	ErrInvalidArgument      = errors.New("quorumkv: invalid argument")
	ErrPermissionDenied     = errors.New("quorumkv: permission denied")
	ErrUnauthenticated      = errors.New("quorumkv: unauthenticated")
	ErrResourceExhausted    = errors.New("quorumkv: resource exhausted")
	ErrNamespaceNotEmpty    = errors.New("quorumkv: namespace not empty")
	ErrSchemaVersion        = errors.New("quorumkv: unsupported schema version")
	ErrStorageForeignNode   = errors.New("quorumkv: storage belongs to another node")
	ErrStorageCorrupt       = errors.New("quorumkv: storage corruption detected")
	ErrStorageLocked        = errors.New("quorumkv: storage directory already in use")
	ErrClusterAlreadyExists = errors.New("quorumkv: raft state already present")
	ErrStalenessBound       = errors.New("quorumkv: staleness bound exceeded")
	ErrIdempotencyConflict  = errors.New("quorumkv: idempotency key reused with different request")
	ErrLastVoter            = errors.New("quorumkv: cannot remove the last voter")
	ErrUnsafeMembership     = errors.New("quorumkv: membership change would destroy quorum")
	ErrMembershipInProgress = errors.New("quorumkv: another membership change is in progress")
)
