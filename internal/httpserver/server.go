package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Server runs the public redirect and private Caddy HTTP servers together.
type Server struct {
	public *http.Server
	caddy  *http.Server
	logger *slog.Logger
}

// New constructs a Server with production HTTP timeouts.
func New(publicAddress, caddyAddress string, store MappingStore, logger *slog.Logger) *Server {
	return &Server{
		public: configuredServer(publicAddress, LogRequests(logger, RedirectHandler(store))),
		caddy:  configuredServer(caddyAddress, CaddyHandler(store)),
		logger: logger,
	}
}

// Run serves until the context is canceled or either listener fails.
func (s *Server) Run(ctx context.Context) error {
	publicListener, err := net.Listen("tcp", s.public.Addr)
	if err != nil {
		return err
	}
	caddyListener, err := net.Listen("tcp", s.caddy.Addr)
	if err != nil {
		publicListener.Close()
		return err
	}

	s.logger.Info("server started", "public_address", s.public.Addr, "caddy_address", s.caddy.Addr)
	errorsCh := make(chan error, 2)
	go func() { errorsCh <- s.public.Serve(publicListener) }()
	go func() { errorsCh <- s.caddy.Serve(caddyListener) }()

	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-errorsCh:
		if !errors.Is(serveErr, http.ErrServerClosed) {
			s.logger.Error("server stopped", "error", serveErr)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	publicErr := s.public.Shutdown(shutdownCtx)
	caddyErr := s.caddy.Shutdown(shutdownCtx)
	if publicErr != nil {
		return publicErr
	}
	if caddyErr != nil {
		return caddyErr
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
}

func configuredServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
