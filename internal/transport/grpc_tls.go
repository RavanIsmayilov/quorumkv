package transport

import (
	"fmt"

	"google.golang.org/grpc/credentials"

	"quorumkv/internal/config"
)

func ServerCredentials(cfg config.TLSConfig) (credentials.TransportCredentials, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	tlsConfig, err := BuildTLSConfig(cfg, true)
	if err != nil {
		return nil, fmt.Errorf("transport: build server tls config: %w", err)
	}
	return credentials.NewTLS(tlsConfig), nil
}

func ClientCredentials(cfg config.TLSConfig) (credentials.TransportCredentials, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	tlsConfig, err := BuildTLSConfig(cfg, false)
	if err != nil {
		return nil, fmt.Errorf("transport: build client tls config: %w", err)
	}
	return credentials.NewTLS(tlsConfig), nil
}
