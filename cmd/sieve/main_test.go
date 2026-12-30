package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rejisterjack/sieve"
	"github.com/rejisterjack/sieve/flaglog"
)

// Exercise the actual command dispatcher and flag sets. These tests run serially
// because main reads process arguments and writes to stdout.
func runLogs(t *testing.T, args ...string) string {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	prevArgs, prevOut := os.Args, os.Stdout
	defer func() { os.Args, os.Stdout = prevArgs, prevOut }()
	os.Args = append([]string{"sieve", "logs"}, args...)
	os.Stdout = out
	main()
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLogsFromFileRules(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PORT", "")
	const config = `disable_builtin: true
include_input: true
rules:
  - {category: review, pattern: orange, risk: suspicious}
  - {category: stop, pattern: violet, risk: blocked}
  - {category: review, pattern: green, risk: suspicious}
`
	if err := os.WriteFile("fixture.yaml", []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := sieve.LoadFile("fixture.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg := file.ToConfig()
	cfg.Logger = flaglog.New(file.LogPath)
	engine, err := sieve.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct{ source, text string }{
		{"safe", "ordinary"}, {"warn", "orange green"}, {"stop", "violet"},
		{"both", "orange violet"}, {"last", "green violet"},
	} {
		engine.ScanWithSource(row.text+" private-note", row.source)
	}
	want := "total: 4\nby_risk:\n  blocked: 3\n  suspicious: 1\nby_category:\n  review: 3\n  stop: 3\n"
	if got := runLogs(t, "--summary"); got != want {
		t.Fatalf("ordered counts, deduplicated per entry: %q", got)
	}
	// The first match after *both* filters is the fourth original input.
	got := runLogs(t, "-path", file.LogPath, "-category", "review", "-risk", "blocked", "-limit", "1")
	var entry flaglog.Entry
	if err := json.Unmarshal([]byte(got), &entry); err != nil || entry.Source != "both" ||
		entry.Risk != sieve.RiskBlocked || len(entry.Matches) != 2 || strings.Contains(got, "private-note") {
		t.Fatalf("expected one redacted event, got %q, err=%v", got, err)
	}
	if got := runLogs(t, "-category", "missing"); got != "" {
		t.Fatalf("unexpected result for missing category: %q", got)
	}
}

// Run exit paths in child processes so a malformed log or config cannot end the
// test runner. A truncated file must fail before emitting any partial summary.
func TestCLIExit(t *testing.T) {
	if len(os.Args) >= 3 && os.Args[2] == "--" && os.Getenv("SIEVE_TEST_CHILD") == "1" {
		os.Args = append([]string{"sieve"}, os.Args[3:]...)
		main()
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.jsonl"), []byte("{\"risk\":\"blocked\"}\n{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args    string
		code    int
		message string
	}{
		{"help", 0, "usage: sieve"},
		{"unknown", 2, "unknown command"},
		{"logs -limit -1", 1, "invalid risk or limit"},
		{"logs -risk high", 1, "invalid risk or limit"},
		{"logs -path broken.jsonl -summary", 1, "read log:"},
		{"serve -config missing.yaml", 1, "load config:"},
		{"-config missing.yaml", 1, "load config:"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			args := append([]string{"-test.run=^TestCLIExit$", "--"}, strings.Fields(tc.args)...)
			cmd := exec.CommandContext(t.Context(), exe, args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "SIEVE_TEST_CHILD=1")
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			if cmd.ProcessState.ExitCode() != tc.code || !strings.Contains(string(out), tc.message) ||
				strings.Contains(string(out), "total:") {
				t.Fatalf("unexpected exit %d: %s", cmd.ProcessState.ExitCode(), out)
			}
		})
	}
}
