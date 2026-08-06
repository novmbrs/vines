package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/novmbrs/vines/internal/domain"
)

func TestMappingCRUD(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "vines.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	mapping := domain.Mapping{
		Hostname: "example.com", Destination: "https://example.net/video", StatusCode: 302, Enabled: true,
	}
	if err := store.Create(ctx, mapping); err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(ctx, mapping.Hostname)
	if err != nil {
		t.Fatal(err)
	}
	if got.Destination != mapping.Destination || !got.Enabled {
		t.Fatalf("unexpected mapping: %#v", got)
	}

	got.Destination = "https://example.net/new"
	got.StatusCode = 301
	got.Enabled = false
	if err := store.Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	mappings, err := store.List(ctx)
	if err != nil || len(mappings) != 1 || mappings[0].Destination != got.Destination || mappings[0].Enabled {
		t.Fatalf("unexpected list: %#v, %v", mappings, err)
	}

	if err := store.Delete(ctx, mapping.Hostname); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, mapping.Hostname); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v, want not found", err)
	}
}
