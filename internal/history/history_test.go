package history

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lib/pq"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"KUBEPQC_DATABASE_URL", "KUBEPQC_POSTGRES_HOST", "KUBEPQC_POSTGRES_PASSWORD", "KUBEPQC_HISTORY_SCOPE", "KUBEPQC_HISTORY_LIMIT"} {
		t.Setenv(k, "")
	}
}

func TestDisabledAndIncomplete(t *testing.T) {
	clearEnv(t)
	if s, err := Open(context.Background(), ""); err != nil || s != nil {
		t.Fatal("expected in-memory mode")
	}
	t.Setenv("KUBEPQC_HISTORY_SCOPE", "test")
	if _, err := Open(context.Background(), ""); !errors.Is(err, errConfig) {
		t.Fatal("missing connection silently disabled history")
	}
	for _, v := range []string{"0", "-1", "10001", "oops"} {
		t.Setenv("KUBEPQC_HISTORY_LIMIT", v)
		if _, err := Open(context.Background(), ""); err == nil || !strings.Contains(err.Error(), "HISTORY_LIMIT") {
			t.Errorf("invalid history limit accepted: %s", v)
		}
	}
}

func TestConnectionConfig(t *testing.T) {
	pass := "test-value containing spaces@#%':\\&?"
	c, err := connectionConfig("", "scanner-postgres", pass)
	if err != nil || c.User != "kubepqc" || c.Database != "kubepqc" || c.Password != pass || c.Host != "scanner-postgres" || c.ConnectTimeout <= 0 {
		t.Fatal("bundled credentials misparsed")
	}
	const syntheticURL = "postgres://test:synthetic@db.example.invalid/scan?sslmode="
	c, err = connectionConfig(syntheticURL+"verify-full", "", "")
	if err != nil || c.SSLMode != pq.SSLModeVerifyFull {
		t.Fatal("verified external URL rejected")
	}
	for _, args := range [][3]string{
		{syntheticURL + "disable", "", ""},
		{syntheticURL + "require", "", ""},
		{syntheticURL + "verify-full", "mixed", "mixed"},
		{"postgres://test:synthetic%ZZ@example.invalid", "", ""},
		{"", "host", ""},
		{"", "host,another", pass},
	} {
		_, err := connectionConfig(args[0], args[1], args[2])
		if err == nil || strings.Contains(err.Error(), "synthetic") || strings.Contains(err.Error(), pass) {
			t.Error("configuration accepted or sensitive details disclosed")
		}
	}
}

func TestListBounds(t *testing.T) {
	for _, n := range []int{0, -1, 101} {
		if _, err := (&Store{}).List(context.Background(), n); err == nil {
			t.Fatal("unbounded history list")
		}
	}
}
