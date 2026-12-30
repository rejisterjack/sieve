package sieve

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveListenAddr(t *testing.T) {
	t.Setenv("PORT", "")
	if got := resolveListenAddr(""); got != ":8080" {
		t.Fatalf("empty: got %q", got)
	}
	if got := resolveListenAddr(":9090"); got != ":9090" {
		t.Fatalf("configured: got %q", got)
	}

	t.Setenv("PORT", "1234")
	if got := resolveListenAddr(":8080"); got != "0.0.0.0:1234" {
		t.Fatalf("PORT overrides yaml: got %q", got)
	}

	t.Setenv("PORT", ":5678")
	if got := resolveListenAddr(":8080"); got != "0.0.0.0:5678" {
		t.Fatalf("PORT with colon: got %q", got)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, cfg := range []Config{{BlockOn: "bloked"}, {DisableBuiltin: true}, {CustomRules: []Rule{{Category: "qa", Pattern: "test", Risk: "unknown"}}}, {CustomRules: []Rule{{Category: "qa"}}}} {
		if _, err := New(cfg); err == nil {
			t.Fatal("invalid config accepted")
		}
	}
	for _, body := range []string{"block_onn: blocked", "webhook_url: missing", "block_on: blocked\n---\nblock_on: safe"} {
		path := filepath.Join(t.TempDir(), "qa.yaml")
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadFile(path); err == nil {
			t.Fatal("invalid YAML configuration accepted")
		}
	}
}
