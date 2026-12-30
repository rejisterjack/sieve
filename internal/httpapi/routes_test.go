package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rejisterjack/sieve"
	"github.com/rejisterjack/sieve/internal/httpapi/demo"
)

func TestPublicRoutes(t *testing.T) {
	engine, err := sieve.New(sieve.Config{})
	if err != nil {
		t.Fatal(err)
	}
	server := New(engine, nil, "")
	get := func(path string, status int, contentType string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		server.Mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != status || !strings.HasPrefix(rec.Header().Get("Content-Type"), contentType) {
			t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Header().Get("Content-Type"))
		}
		return rec
	}
	if body := get("/healthz", 200, "application/json").Body.String(); body != "{\"ok\":true}" {
		t.Fatalf("health response %q", body)
	}
	home := get("/", 200, "text/html")
	if home.Body.Len() == 0 || home.Body.String() != get("/demo/", 200, "text/html").Body.String() {
		t.Fatal("embedded demo differs between entry points")
	}
	get("/missing", 404, "text/plain")
	get("/v1/scan", 405, "text/plain")

	corpus, err := demo.LoadExamples()
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Examples []struct {
			ID, Expect, Preview string
		}
	}
	// Reject unexpected fields, especially the full text of the scraped page.
	dec := json.NewDecoder(get("/v1/examples", 200, "application/json").Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&list); err != nil || len(list.Examples) == 0 || len(list.Examples) != len(corpus) {
		t.Fatalf("catalog size %d, err=%v", len(list.Examples), err)
	}
	seen := map[string]bool{}
	for i, item := range list.Examples {
		ex := corpus[i]
		if item.ID == "" || seen[item.ID] || item.ID != ex.ID || item.Expect != ex.Expect ||
			item.Preview == "" || item.Preview != ex.Preview {
			t.Fatalf("unexpected catalog item at %d: %+v", i, item)
		}
		seen[item.ID] = true
	}
}

func TestSourceByteBoundaryAndTrailingData(t *testing.T) {
	engine, err := sieve.New(sieve.Config{})
	if err != nil {
		t.Fatal(err)
	}
	server := New(engine, nil, "")
	source := strings.Repeat("é", 128)
	for _, tc := range []struct {
		label, suffix string
		status        int
	}{
		{source, "\n", 200},
		{source + "x", "", 400},
		{source, " trailing", 400},
		{source, strings.Repeat(" ", sieve.MaxRequestBytes), 413},
	} {
		body, err := json.Marshal(scanRequest{Input: "ordinary", Source: tc.label})
		if err != nil {
			t.Fatal(err)
		}
		rec := post(server, "/v1/scan", string(body)+tc.suffix)
		var reply scanResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil || rec.Code != tc.status ||
			reply.OK != (tc.status == 200) || (tc.status != 200 && reply.Error == "") {
			t.Errorf("source=%d suffix=%d: %d %+v, err=%v", len(tc.label), len(tc.suffix), rec.Code, reply, err)
		}
	}
}

func TestWebhookRefusesRedirect(t *testing.T) {
	var original, redirected atomic.Int32
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/original" {
			redirected.Add(1)
			return
		}
		original.Add(1)
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	}))
	defer hook.Close()
	notifyWebhook(hook.URL+"/original", sieve.Result{Risk: sieve.RiskBlocked}, "fixture")
	if original.Load() != 1 || redirected.Load() != 0 {
		t.Fatalf("original=%d redirected=%d", original.Load(), redirected.Load())
	}
}
