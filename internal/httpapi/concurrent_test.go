package httpapi

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"

	"github.com/rejisterjack/sieve"
	"github.com/rejisterjack/sieve/flaglog"
	"github.com/rejisterjack/sieve/internal/httpapi/demo"
)

func TestConcurrentSidecarParityAndDurability(t *testing.T) {
	engine, err := sieve.New(sieve.Config{})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "flags.jsonl")
	srv := New(engine, flaglog.New(file), "")
	examples, err := demo.LoadExamples()
	if err != nil || len(examples) == 0 {
		t.Fatalf("missing corpus: %v", err)
	}
	var wg sync.WaitGroup
	want := 0
	for range 4 {
		for _, ex := range examples {
			if ex.Expect != "safe" {
				want++
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				body, err := json.Marshal(scanRequest{Input: ex.Input, Source: ex.ID})
				if err != nil {
					t.Error(err)
					return
				}
				response := post(srv, "/v1/scan", string(body))
				var result scanResponse
				if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || string(result.Risk) != ex.Expect || result.OK != (ex.Expect != "blocked") {
					t.Errorf("example %s: HTTP %d risk %q, err=%v", ex.ID, response.Code, result.Risk, err)
				}
			}()
		}
	}
	wg.Wait()
	entries, err := flaglog.ReadEntries(file)
	if err != nil || len(entries) != want {
		t.Errorf("reopened log: %d entries, want %d, err=%v", len(entries), want, err)
	}
}
