package node

import (
	"errors"
	"fmt"

	"github.com/hashicorp/raft"

	"quorumkv/internal/common"
)

func translateRaftError(err error) error {
	switch {
	case errors.Is(err, raft.ErrNotLeader):
		return common.ErrNotLeader
	case errors.Is(err, raft.ErrLeadershipLost),
		errors.Is(err, raft.ErrLeadershipTransferInProgress),
		errors.Is(err, raft.ErrEnqueueTimeout),
		errors.Is(err, raft.ErrRaftShutdown):
		return fmt.Errorf("%w: %v", common.ErrUnavailable, err)
	default:
		return err
	}
}
