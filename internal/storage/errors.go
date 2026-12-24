package storage

import "errors"

var (
	ErrLocked         = errors.New("storage: directory locked by another process")
	ErrForeignNode    = errors.New("storage: data directory belongs to a different node id")
	ErrForeignCluster = errors.New("storage: data directory belongs to a different cluster id")
	ErrCorrupt        = errors.New("storage: metadata corrupt")
	ErrNotInitialized = errors.New("storage: node metadata not initialized")
)
