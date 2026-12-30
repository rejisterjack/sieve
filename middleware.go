package sieve

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// MaxRequestBytes bounds requests handled by the sidecar and body middleware.
const MaxRequestBytes = 1 << 20

// MiddlewareOptions configures how Middleware extracts text to scan.
type MiddlewareOptions struct {
	// SourceLabel is passed to FlagLogger / ScanWithSource.
	SourceLabel string
	// Header, if set, is scanned instead of the request body (e.g. "X-User-Message").
	Header string
	// Query, if set, is scanned from the URL query parameter of that name.
	Query string
	// JSONField, if set with a JSON body, extracts that top-level string field to scan.
	// When empty and body is used, the raw body bytes are scanned as text.
	JSONField string
}

// Middleware returns net/http middleware that scans inbound input and rejects
// blocked requests with HTTP 403 and a JSON body matching the sidecar shape.
func (s *Sieve) Middleware(opts MiddlewareOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if opts.Header == "" && opts.Query == "" {
				r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBytes)
			}
			input, body, err := extractInput(r, opts)
			if err != nil {
				status := http.StatusBadRequest
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) {
					status = http.StatusRequestEntityTooLarge
				}
				writeMWJSON(w, status, map[string]any{
					"ok":    false,
					"error": err.Error(),
				})
				return
			}
			if body != nil {
				r.Body = io.NopCloser(bytes.NewReader(body))
			}
			if input == "" {
				next.ServeHTTP(w, r)
				return
			}

			result := s.ScanWithSource(input, opts.SourceLabel)
			if s.ShouldBlock(result) {
				writeMWJSON(w, http.StatusForbidden, map[string]any{
					"ok":      false,
					"risk":    result.Risk,
					"matches": result.Matches,
					"error":   "input blocked by sieve",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractInput(r *http.Request, opts MiddlewareOptions) (string, []byte, error) {
	if opts.Header != "" {
		return singleValue(r.Header.Values(opts.Header))
	}
	if opts.Query != "" {
		return singleValue(r.URL.Query()[opts.Query])
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", nil, err
	}
	_ = r.Body.Close()

	if opts.JSONField != "" {
		var m map[string]any
		if err := json.Unmarshal(body, &m); err != nil {
			return "", body, err
		}
		v, ok := m[opts.JSONField].(string)
		if !ok {
			return "", body, fmt.Errorf("expected a string field")
		}
		return v, body, nil
	}
	return string(body), body, nil
}

func writeMWJSON(w http.ResponseWriter, status int, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func singleValue(values []string) (string, []byte, error) {
	if len(values) != 1 {
		return "", nil, fmt.Errorf("expected one input value")
	}
	return values[0], nil, nil
}
