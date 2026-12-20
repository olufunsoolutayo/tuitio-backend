package config

import (
	"testing"
	"time"
)

func TestLoadAPICacheSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/tuitio")
	t.Setenv("SOROBAN_RPC_URL", "https://rpc.example")
	t.Setenv("REGISTRY_CONTRACT", "registry")
	t.Setenv("ESCROW_CONTRACT", "escrow")
	t.Setenv("API_CACHE_TTL", "3s")
	t.Setenv("API_CACHE_ROUTE_TTLS", "/api/grants*=5s,/api/stats=0s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.APICacheTTL != 3*time.Second {
		t.Errorf("API cache TTL = %s, want 3s", cfg.APICacheTTL)
	}
	if cfg.APICacheRouteTTLs["/api/grants*"] != 5*time.Second {
		t.Errorf("grant route TTL = %s, want 5s", cfg.APICacheRouteTTLs["/api/grants*"])
	}
	if cfg.APICacheRouteTTLs["/api/stats"] != 0 {
		t.Errorf("stats route TTL = %s, want 0", cfg.APICacheRouteTTLs["/api/stats"])
	}
}

func TestParseCacheRouteTTLsRejectsInvalidEntries(t *testing.T) {
	for _, raw := range []string{
		"/healthz=5s",
		"/api/grants?status=active=5s",
		"/api/gr*ants=5s",
		"/api/stats=forever",
		"/api/stats=-1s",
		"/api/stats",
	} {
		if _, err := parseCacheRouteTTLs(raw); err == nil {
			t.Errorf("parseCacheRouteTTLs(%q) succeeded, want error", raw)
		}
	}
}
