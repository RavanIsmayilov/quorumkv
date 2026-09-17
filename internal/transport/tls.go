package transport

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"quorumkv/internal/config"
)

func BuildTLSConfig(cfg config.TLSConfig, isServer bool) (*tls.Config, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	tlsCfg := &tls.Config{
		MinVersion: minVersion(cfg.MinVersion),
	}
	if cfg.CertFile != "" || cfg.KeyFile != "" || isServer {
		cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("transport: load key pair: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}
	if cfg.CAFile != "" {
		pool := x509.NewCertPool()
		data, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("transport: read ca file: %w", err)
		}
		if !pool.AppendCertsFromPEM(data) {
			return nil, fmt.Errorf("transport: failed to parse ca file %s", cfg.CAFile)
		}
		if isServer {
			tlsCfg.ClientCAs = pool
			if cfg.ClientAuth {
				tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
			}
		} else {
			tlsCfg.RootCAs = pool
		}
	}
	if cfg.InsecureSkipVerify {
		tlsCfg.InsecureSkipVerify = true
	}
	return tlsCfg, nil
}

func minVersion(name string) uint16 {
	switch name {
	case "1.3":
		return tls.VersionTLS13
	case "1.2", "":
		return tls.VersionTLS12
	default:
		return tls.VersionTLS12
	}
}

func VerifyPeerAllowlist(allowlist []string, peerCommonName string) error {
	if len(allowlist) == 0 {
		return nil
	}
	for _, allowed := range allowlist {
		if allowed == peerCommonName {
			return nil
		}
	}
	return fmt.Errorf("transport: peer %q not in allowlist", peerCommonName)
}
