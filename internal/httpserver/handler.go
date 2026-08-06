package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/novmbrs/vines/internal/domain"
)

// MappingStore provides hostname lookups to the HTTP handlers.
type MappingStore interface {
	Get(context.Context, string) (domain.Mapping, error)
}

// RedirectHandler redirects enabled hostnames to their exact stored destination.
func RedirectHandler(store MappingStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hostname, err := requestHostname(r.Host)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		mapping, err := store.Get(r.Context(), hostname)
		if err != nil || !mapping.Enabled {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Location", mapping.Destination)
		w.WriteHeader(mapping.StatusCode)
	})
}

// CaddyHandler serves private health and on-demand TLS authorization endpoints.
func CaddyHandler(store MappingStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /allow", func(w http.ResponseWriter, r *http.Request) {
		hostname, err := domain.NormalizeHostname(r.URL.Query().Get("domain"))
		if err != nil {
			http.Error(w, "denied", http.StatusForbidden)
			return
		}
		mapping, err := store.Get(r.Context(), hostname)
		if err != nil || !mapping.Enabled {
			http.Error(w, "denied", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

// LogRequests records public HTTP requests as structured slog events.
func LogRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		response := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(response, r)
		logger.Info("request",
			"method", r.Method,
			"host", r.Host,
			"path", r.URL.Path,
			"status", response.status,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func requestHostname(value string) (string, error) {
	host := value
	if split, _, err := net.SplitHostPort(value); err == nil {
		host = split
	} else if strings.Contains(value, ":") {
		return "", errors.New("invalid host")
	}
	return domain.NormalizeHostname(host)
}
