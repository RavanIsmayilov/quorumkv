package console

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	"quorumkv/internal/client"
	"quorumkv/internal/web"
)

const shutdownTimeout = 3 * time.Second

type Options struct {
	Listen       string
	AllowedHosts []string
	Members      []Member
	KV           *client.Client
	Admin        *client.Client
	Writer       *Writer
	Control      Controller
	Logger       *slog.Logger
}

func Run(ctx context.Context, opts Options) error {
	listener, err := net.Listen("tcp", opts.Listen)
	if err != nil {
		return err
	}
	group, ctx := errgroup.WithContext(ctx)
	monitor := NewMonitor(opts.Members, opts.Admin, opts.Writer, opts.Control, opts.Logger)
	server := &http.Server{
		Handler:           newHandler(ctx, opts, monitor),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if opts.Writer != nil {
		opts.Writer.Start(ctx)
	}
	group.Go(func() error {
		monitor.Run(ctx)
		return nil
	})
	group.Go(func() error {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	group.Go(func() error {
		<-ctx.Done()
		return stop(server)
	})
	opts.Logger.Info("console started", "url", "http://"+listener.Addr().String())
	return group.Wait()
}

func stop(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return server.Close()
	}
	return err
}

func newHandler(ctx context.Context, opts Options, monitor *Monitor) http.Handler {
	api := NewAPI(ctx, monitor, opts.Writer, opts.KV, opts.Admin)
	mux := http.NewServeMux()
	mux.Handle("/api/", api.Handler())
	mux.Handle("/", web.Handler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return secure(opts.AllowedHosts, mux)
}

func secure(allowedHosts []string, next http.Handler) http.Handler {
	hosts := append([]string{"localhost", "127.0.0.1", "::1"}, allowedHosts...)
	sameOrigin := http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(hosts, hostName(r.Host)) {
			http.Error(w, "This host name is not allowed. Start the console with --allowed-host to add it.", http.StatusForbidden)
			return
		}
		header := w.Header()
		header.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		sameOrigin.ServeHTTP(w, r)
	})
}

func hostName(hostPort string) string {
	host, _, err := net.SplitHostPort(hostPort)
	if err != nil {
		return hostPort
	}
	return host
}
