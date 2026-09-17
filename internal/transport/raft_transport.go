package transport

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/hashicorp/raft"

	"quorumkv/internal/config"
)

type tlsStreamLayer struct {
	listener  net.Listener
	tlsConfig *tls.Config
	allowlist []string
}

func newTLSStreamLayer(bindAddr string, tlsConfig *tls.Config, allowlist []string) (*tlsStreamLayer, error) {
	listener, err := tls.Listen("tcp", bindAddr, tlsConfig)
	if err != nil {
		return nil, fmt.Errorf("transport: listen raft tls: %w", err)
	}
	return &tlsStreamLayer{listener: listener, tlsConfig: tlsConfig, allowlist: allowlist}, nil
}

func (l *tlsStreamLayer) Dial(address raft.ServerAddress, timeout time.Duration) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", string(address), l.tlsConfig)
	if err != nil {
		return nil, err
	}
	if len(l.allowlist) > 0 {
		state := conn.ConnectionState()
		if len(state.PeerCertificates) == 0 {
			conn.Close()
			return nil, fmt.Errorf("transport: peer presented no certificate")
		}
		cn := state.PeerCertificates[0].Subject.CommonName
		if err := VerifyPeerAllowlist(l.allowlist, cn); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return conn, nil
}

func (l *tlsStreamLayer) Accept() (net.Conn, error) {
	return l.listener.Accept()
}

func (l *tlsStreamLayer) Close() error {
	return l.listener.Close()
}

func (l *tlsStreamLayer) Addr() net.Addr {
	return l.listener.Addr()
}

func NewRaftTransport(cfg *config.Config, logWriter io.Writer) (*raft.NetworkTransport, error) {
	if cfg.RaftTLS.Enabled {
		tlsConfig, err := BuildTLSConfig(cfg.RaftTLS, true)
		if err != nil {
			return nil, err
		}
		tlsConfig.ClientAuth = tls.NoClientCert
		if cfg.RaftTLS.ClientAuth {
			tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
		}
		layer, err := newTLSStreamLayer(cfg.RaftAddress, tlsConfig, cfg.RaftTLS.AllowedPeerIDs)
		if err != nil {
			return nil, err
		}
		return raft.NewNetworkTransport(layer, 3, 10*time.Second, logWriter), nil
	}
	addr, err := net.ResolveTCPAddr("tcp", cfg.RaftAddress)
	if err != nil {
		return nil, fmt.Errorf("transport: resolve raft address: %w", err)
	}
	transport, err := raft.NewTCPTransport(cfg.RaftAddress, addr, 3, 10*time.Second, logWriter)
	if err != nil {
		return nil, fmt.Errorf("transport: new tcp transport: %w", err)
	}
	return transport, nil
}
