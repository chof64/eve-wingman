package app

import (
	"slices"
	"testing"

	"go.laravel.com/config"
)

const (
	testDirectURL = "postgres://app:secret@db.internal/app"
	testPooledURL = "postgres://app:secret@pooler.internal:6432/app"
)

func configured(t *testing.T, vars map[string]string) *config.Config {
	t.Helper()

	cfg := &config.Config{}
	configure(cfg, config.NewEnv(vars))

	return cfg
}

func TestConfigureUsesDirectURLAlone(t *testing.T) {
	cfg := configured(t, map[string]string{"DB_URL": testDirectURL})

	if cfg.Database.URL != testDirectURL {
		t.Errorf("default URL = %q, want direct %q", cfg.Database.URL, testDirectURL)
	}
	if got := cfg.Database.Connections["direct"].URL; got != testDirectURL {
		t.Errorf("direct URL = %q, want %q", got, testDirectURL)
	}
	if len(cfg.Database.ReadHosts) != 0 {
		t.Errorf("read hosts = %v, want none", cfg.Database.ReadHosts)
	}
}

func TestConfigurePrefersPooledURL(t *testing.T) {
	cfg := configured(t, map[string]string{
		"DB_URL":        testDirectURL,
		"DB_POOLED_URL": testPooledURL,
	})

	if cfg.Database.URL != testPooledURL {
		t.Errorf("default URL = %q, want pooled %q", cfg.Database.URL, testPooledURL)
	}
	if got := cfg.Database.Connections["direct"].URL; got != testDirectURL {
		t.Errorf("direct URL = %q, want %q", got, testDirectURL)
	}
}

func TestConfigureParsesReplicaList(t *testing.T) {
	cfg := configured(t, map[string]string{
		"DB_URL":          testDirectURL,
		"DB_REPLICAS_URL": "replica-1.internal,replica-2.internal:5433",
	})

	want := []string{"replica-1.internal", "replica-2.internal:5433"}
	if !slices.Equal(cfg.Database.ReadHosts, want) {
		t.Errorf("read hosts = %v, want %v", cfg.Database.ReadHosts, want)
	}
}

func TestConfigureKeepsOtherDatabaseSettings(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.Sticky = config.NeverSticky
	cfg.Database.MaxConnections = 5

	configure(cfg, config.NewEnv(map[string]string{"DB_URL": testDirectURL}))

	if cfg.Database.Sticky != config.NeverSticky {
		t.Errorf("sticky = %v, want NeverSticky", cfg.Database.Sticky)
	}
	if cfg.Database.MaxConnections != 5 {
		t.Errorf("max connections = %d, want 5", cfg.Database.MaxConnections)
	}
}
