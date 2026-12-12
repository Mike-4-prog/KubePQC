//go:build integration

package history

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Use a disposable PostgreSQL instance only. This test creates the production
// table if absent, never drops it and isolates rows by a unique test scope.
func TestPostgres(t *testing.T) {
	clearEnv(t)
	if u := os.Getenv("KUBEPQC_TEST_DATABASE_URL"); u != "" {
		t.Setenv("KUBEPQC_DATABASE_URL", u)
	} else if p := os.Getenv("KUBEPQC_TEST_POSTGRES_PASSWORD"); p != "" {
		t.Setenv("KUBEPQC_POSTGRES_HOST", "127.0.0.1")
		t.Setenv("KUBEPQC_POSTGRES_PASSWORD", p)
	} else {
		t.Skip("set KUBEPQC_TEST_DATABASE_URL or KUBEPQC_TEST_POSTGRES_PASSWORD for a disposable database")
	}
	t.Setenv("KUBEPQC_HISTORY_SCOPE", fmt.Sprintf("test/%d", time.Now().UnixNano()))
	t.Setenv("KUBEPQC_HISTORY_LIMIT", "2")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	open := func(ns string) *Store {
		t.Helper()
		s, err := Open(ctx, ns)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return s
	}
	s := open("a")
	other := open("b")
	if err := s.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if rows, err := s.List(ctx, 100); err != nil || rows == nil || len(rows) != 0 {
		t.Fatal("expected empty array for new scope")
	}
	first := []byte(`{"schemaVersion":"v1","generatedAt":"2026-01-01T10:00:00Z","score":null,"findings":null}`)
	next := []byte(`{"schemaVersion":"v2","generatedAt":"2026-01-01T10:05:00Z","score":0,"findings":[{"source":"test"}]}`)
	for _, store := range []*Store{s, other} {
		if err := store.Save(ctx, first); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := s.List(ctx, 1)
	if err != nil || len(rows) != 1 || rows[0].Score != nil || rows[0].Findings != 0 {
		t.Fatal("empty report lost or score fabricated")
	}
	firstID := rows[0].ID
	if _, err := other.Load(ctx, firstID); !errors.Is(err, ErrNotFound) {
		t.Fatal("namespace isolation failed")
	}
	if err := s.Save(ctx, next); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, []byte(`{"schemaVersion":"redact-this","findings":[]}`)); err == nil || strings.Contains(err.Error(), "redact-this") {
		t.Fatal("invalid report inserted or error leaked report details")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open("a")
	rows, err = s.List(ctx, 100)
	if err != nil || len(rows) != 2 || rows[0].ID <= firstID || rows[0].SchemaVersion != "v2" || rows[0].Findings != 1 || rows[0].Score == nil || *rows[0].Score != 0 || rows[1].ID != firstID {
		t.Fatal("metadata, ordering or rollback failed")
	}
	if data, err := s.Load(ctx, rows[0].ID); err != nil || !bytes.Equal(data, next) {
		t.Fatal("report changed after reconnect")
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.Save(ctx, next); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if rows, err := s.List(ctx, 100); err != nil || len(rows) != 2 {
		t.Error("concurrent saves exceeded retention")
	}
	if _, err := s.Load(ctx, firstID); !errors.Is(err, ErrNotFound) {
		t.Error("old report was not pruned")
	}
	if rows, err := other.List(ctx, 100); err != nil || len(rows) != 1 {
		t.Error("another namespace was pruned")
	}
}
