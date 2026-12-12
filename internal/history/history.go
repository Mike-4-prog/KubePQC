// Package history stores the dashboard's versioned, redacted reports.
// Callers must never pass raw Kubernetes objects or credentials to Save.
package history

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

var (
	ErrNotFound    = errors.New("scan not found")
	errConfig      = errors.New("invalid history configuration")
	errUnavailable = errors.New("scan history unavailable")
)

const (
	maxReportBytes = 32 << 20
	queryTimeout   = 10 * time.Second
)

type Store struct {
	db    *sql.DB
	scope string
	limit int
}

type Entry struct {
	ID            int64     `json:"id"`
	GeneratedAt   time.Time `json:"generatedAt"`
	Findings      int       `json:"findings"`
	Score         *int      `json:"score"`
	SchemaVersion string    `json:"schemaVersion"`
}

// Open returns (nil, nil) when history is disabled. A broken connection
// configuration must never silently turn a durable installation into an
// in-memory one. Driver errors may contain secrets or report contents.
func Open(ctx context.Context, namespace string) (*Store, error) {
	rawURL, host, password := os.Getenv("KUBEPQC_DATABASE_URL"), os.Getenv("KUBEPQC_POSTGRES_HOST"), os.Getenv("KUBEPQC_POSTGRES_PASSWORD")
	scope, keep := os.Getenv("KUBEPQC_HISTORY_SCOPE"), os.Getenv("KUBEPQC_HISTORY_LIMIT")
	if rawURL == "" && host == "" && password == "" && scope == "" && keep == "" {
		return nil, nil
	}
	if strings.TrimSpace(scope) == "" || len(scope) > 256 || strings.Contains(namespace, ":") {
		return nil, errConfig
	}
	limit := 100
	if keep != "" {
		n, err := strconv.Atoi(keep)
		if err != nil || n < 1 || n > 10000 {
			return nil, errors.New("KUBEPQC_HISTORY_LIMIT must be 1–10000")
		}
		limit = n
	}
	cfg, err := connectionConfig(rawURL, host, password)
	if err != nil {
		return nil, err
	}
	driver, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		return nil, errConfig
	}
	db := sql.OpenDB(driver)
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	s := &Store{db: db, scope: scope + ":" + namespace, limit: limit}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func connectionConfig(rawURL, host, password string) (pq.Config, error) {
	external := rawURL != ""
	if external {
		if host != "" || password != "" || !(strings.HasPrefix(rawURL, "postgres://") || strings.HasPrefix(rawURL, "postgresql://")) {
			return pq.Config{}, errConfig
		}
	} else {
		if host == "" || password == "" || strings.ContainsAny(host, "/:@,?#") {
			return pq.Config{}, errConfig
		}
		u := url.URL{Scheme: "postgres", Host: host + ":5432", User: url.UserPassword("kubepqc", password), Path: "/kubepqc", RawQuery: "sslmode=disable"}
		rawURL = u.String()
	}
	cfg, err := pq.NewConfig(rawURL)
	if err != nil || cfg.Host == "" || cfg.Database == "" || cfg.Password == "" {
		return pq.Config{}, errConfig
	}
	if external && cfg.SSLMode != pq.SSLModeVerifyFull {
		return pq.Config{}, errors.New("external scan history requires sslmode=verify-full")
	}
	cfg.ConnectTimeout = 4 * time.Second
	cfg.ApplicationName = "kubepqc"
	return cfg, nil
}

func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return errUnavailable
	}
	return nil
}

func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		return errUnavailable
	}
	return nil
}

// Migration and retention run under transaction-scoped advisory locks. This
// handles overlapping pods during upgrades without serializing other scopes.
func (s *Store) migrate(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errUnavailable
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		"SELECT pg_advisory_xact_lock(hashtext('kubepqc_history_migration'))",
		`CREATE TABLE IF NOT EXISTS kubepqc_scans (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			scope text NOT NULL,
			generated_at timestamptz NOT NULL,
			findings integer NOT NULL,
			score smallint CHECK (score BETWEEN 0 AND 100),
			schema_version text NOT NULL,
			report json NOT NULL
		)`,
		"CREATE INDEX IF NOT EXISTS kubepqc_scans_scope_idx ON kubepqc_scans (scope, id DESC)",
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return errors.New("could not initialize scan history schema")
		}
	}
	if err := tx.Commit(); err != nil {
		return errUnavailable
	}
	return nil
}

// Save writes and prunes atomically. PostgreSQL json preserves the original
// report bytes. The lightweight list query never loads the stored payloads.
func (s *Store) Save(ctx context.Context, reportJSON []byte) error {
	if len(reportJSON) > maxReportBytes {
		return errors.New("scan report exceeds 32 MiB history limit")
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errUnavailable
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", s.scope); err != nil {
		return errUnavailable
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO kubepqc_scans (scope, generated_at, findings, score, schema_version, report)
		SELECT $1, (r->>'generatedAt')::timestamptz,
			CASE WHEN json_typeof(r->'findings') = 'null' THEN 0 ELSE json_array_length(r->'findings') END,
			(r->>'score')::smallint, r->>'schemaVersion', r FROM (SELECT $2::json AS r) input`,
		s.scope, string(reportJSON)); err != nil {
		return errors.New("could not persist scan report")
	}
	if _, err = tx.ExecContext(ctx, `
		DELETE FROM kubepqc_scans WHERE scope = $1 AND id < (
			SELECT id FROM kubepqc_scans WHERE scope = $1 ORDER BY id DESC LIMIT 1 OFFSET $2
		)`, s.scope, s.limit-1); err != nil {
		return errUnavailable
	}
	if err := tx.Commit(); err != nil {
		return errUnavailable
	}
	return nil
}

func (s *Store) List(ctx context.Context, limit int) ([]Entry, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("history list limit must be 1–100")
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, generated_at, findings, score, schema_version
		FROM kubepqc_scans WHERE scope = $1 ORDER BY id DESC LIMIT $2`, s.scope, limit)
	if err != nil {
		return nil, errUnavailable
	}
	defer rows.Close()
	entries := make([]Entry, 0, limit)
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.GeneratedAt, &e.Findings, &e.Score, &e.SchemaVersion); err != nil {
			return nil, errUnavailable
		}
		e.GeneratedAt = e.GeneratedAt.UTC()
		entries = append(entries, e)
	}
	if rows.Err() != nil {
		return nil, errUnavailable
	}
	return entries, nil
}

func (s *Store) Load(ctx context.Context, id int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	var raw []byte
	err := s.db.QueryRowContext(ctx, "SELECT report FROM kubepqc_scans WHERE scope = $1 AND id = $2", s.scope, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, errUnavailable
	}
	return raw, nil
}
