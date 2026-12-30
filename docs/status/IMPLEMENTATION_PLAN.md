# Sieve implementation plan

2026-12-30 · dev · baseline `52f65ab`

8 tasks · Core 2, Workflow 4, Release 2 · M 7, S 1

Library 2, Middleware 1, Logging 1, Sidecar 1, Demo 1, Packaging 1, Hosting 1

Every local task shares this verification gate. Pass `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build ./cmd/sieve`, `govulncheck ./...`.


## Core

### sieve-01 · Classify normalized inputs using built-in and custom rules

Library · feature · M · Dependencies none

`sieve.go`, `normalize.go`, `corpus_test.go`, `sieve_test.go`

- [x] Check category coverage, normalized matches and safe inputs using the synthetic corpus.

### sieve-02 · Reject invalid rule and threshold configuration

Library · fix · M · Dependencies none

`config.go`, `config_test.go`, `sieve.go`

- [x] Reject unknown fields, multiple YAML documents, invalid thresholds and rules.

## Workflow

### sieve-03 · Bound requests and require configured input

Middleware · fix · M · Dependencies sieve-01, sieve-02

`middleware.go`, `middleware_test.go`

- [x] Reject missing configured input and oversized bodies. Forward valid requests only when allowed.

### sieve-04 · Record flagged events and expose logging failures

Logging · fix · M · Dependencies sieve-01, sieve-02

`flaglog/flaglog.go`, `flaglog/read_test.go`, `internal/httpapi/server_test.go`, `Dockerfile`

- [x] Use private permissions for new files. Return 503 for a required event write failure and verify the nonroot container can append.

### sieve-05 · Serve classification and restrict outbound alerts

Sidecar · fix · M · Dependencies sieve-03, sieve-04

`internal/httpapi/server.go`, `internal/httpapi/server_test.go`, `cmd/sieve/main.go`

- [x] Check scan statuses, alert thresholds and minimized payloads. Bound concurrent delivery, redirects and shutdown.

### sieve-06 · Make fixture results and recovery accessible on phones

Demo · fix · S · Dependencies sieve-05

`internal/httpapi/demo/index.html`, `internal/httpapi/server_test.go`

- [x] Run 19 examples at three widths, then verify retry and return navigation without overflow.

## Release

### sieve-07 · Verify scan benchmarks and sidecar builds

Packaging · test · M · Dependencies sieve-05, sieve-06

`sieve_bench_test.go`, `docs/benchmarks.md`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`

- [x] Run all three benchmarks, race tests, Docker smoke and six target builds.

### sieve-08 · Restore the public site

Hosting · infra · M · Dependencies sieve-01, sieve-02, sieve-03, sieve-04, sieve-05, sieve-06, sieve-07

`README.md`

- [ ] Restore the demo rewrite, verify health, safe and blocked fixture responses and confirm durable logging on the chosen host if retention is needed.

## Master ordered task list

1. Library · Classify normalized inputs using built-in and custom rules · `sieve.go`, `normalize.go`, `corpus_test.go`, `sieve_test.go` · Depends on none · Check category coverage, normalized matches and safe inputs using the synthetic corpus.
2. Library · Reject invalid rule and threshold configuration · `config.go`, `config_test.go`, `sieve.go` · Depends on none · Reject unknown fields, multiple YAML documents, invalid thresholds and rules.
3. Middleware · Bound requests and require configured input · `middleware.go`, `middleware_test.go` · Depends on sieve-01, sieve-02 · Reject missing configured input and oversized bodies. Forward valid requests only when allowed.
4. Logging · Record flagged events and expose logging failures · `flaglog/flaglog.go`, `flaglog/read_test.go`, `internal/httpapi/server_test.go`, `Dockerfile` · Depends on sieve-01, sieve-02 · Use private permissions for new files. Return 503 for a required event write failure and verify the nonroot container can append.
5. Sidecar · Serve classification and restrict outbound alerts · `internal/httpapi/server.go`, `internal/httpapi/server_test.go`, `cmd/sieve/main.go` · Depends on sieve-03, sieve-04 · Check scan statuses, alert thresholds and minimized payloads. Bound concurrent delivery, redirects and shutdown.
6. Demo · Make fixture results and recovery accessible on phones · `internal/httpapi/demo/index.html`, `internal/httpapi/server_test.go` · Depends on sieve-05 · Run 19 examples at three widths, then verify retry and return navigation without overflow.
7. Packaging · Verify scan benchmarks and sidecar builds · `sieve_bench_test.go`, `docs/benchmarks.md`, `.github/workflows/ci.yml`, `.github/workflows/release.yml` · Depends on sieve-05, sieve-06 · Run all three benchmarks, race tests, Docker smoke and six target builds.
8. Hosting · Restore the public site · `README.md` · Depends on sieve-01, sieve-02, sieve-03, sieve-04, sieve-05, sieve-06, sieve-07 · Restore the demo rewrite, verify health, safe and blocked fixture responses and confirm durable logging on the chosen host if retention is needed.

## Parallel work

Classification fixtures and log reader tests run independently. Browser checks require the rebuilt embedded server.

## Assumptions and risks

- Pattern matching has false positives and false negatives. The fixture results measure this corpus only. The default container log is ephemeral. Alert delivery is best effort and bounded.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.
