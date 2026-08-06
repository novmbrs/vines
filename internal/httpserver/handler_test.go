package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/novmbrs/vines/internal/domain"
)

type fakeStore map[string]domain.Mapping

func (store fakeStore) Get(_ context.Context, hostname string) (domain.Mapping, error) {
	mapping, ok := store[hostname]
	if !ok {
		return domain.Mapping{}, domain.ErrNotFound
	}
	return mapping, nil
}

func TestRedirectHandlerUsesExactDestination(t *testing.T) {
	handler := RedirectHandler(fakeStore{"example.com": {
		Hostname: "example.com", Destination: "https://example.net/watch?v=1", StatusCode: 302, Enabled: true,
	}})
	request := httptest.NewRequest(http.MethodGet, "http://example.com/incoming?ignored=true", nil)
	request.Host = "Example.COM:80"
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusFound || response.Header().Get("Location") != "https://example.net/watch?v=1" {
		t.Fatalf("got status %d and location %q", response.Code, response.Header().Get("Location"))
	}
}

func TestRedirectHandlerRejectsUnknownAndDisabledDomains(t *testing.T) {
	handler := RedirectHandler(fakeStore{"disabled.example.com": {Enabled: false}})
	for _, hostname := range []string{"unknown.example.com", "disabled.example.com"} {
		request := httptest.NewRequest(http.MethodGet, "http://"+hostname, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Errorf("%s returned %d", hostname, response.Code)
		}
	}
}

func TestCaddyHandlerOnlyAllowsEnabledDomains(t *testing.T) {
	handler := CaddyHandler(fakeStore{
		"enabled.example.com":  {Enabled: true},
		"disabled.example.com": {Enabled: false},
	})
	for hostname, want := range map[string]int{
		"enabled.example.com": http.StatusOK, "disabled.example.com": http.StatusForbidden, "unknown.example.com": http.StatusForbidden,
	} {
		request := httptest.NewRequest(http.MethodGet, "/allow?domain="+hostname, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("%s returned %d, want %d", hostname, response.Code, want)
		}
	}
}
