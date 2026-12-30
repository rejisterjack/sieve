# Sieve release verification

2026-12-30 · dev · baseline `52f65ab`

**Public release blocked.** The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check.

## Local checks and public probe

- Passed `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build ./cmd/sieve`, `govulncheck ./...`. 21 top-level Go tests passed with no skips. No reachable vulnerabilities reported by govulncheck.
- `go test -run '^$' -bench=BenchmarkScan -benchtime=300ms -benchmem .` passed for safe, blocked and scraped HTML inputs. Timings vary with machine load.
- `docker build -t sieve:smoke .` and loopback container test passed. Health and examples loaded, POST /v1/examples/scraped_page/scan returned 403 and `/sieve logs -path /tmp/sieve.log -summary` showed exactly one blocked event.
- Chrome scanned every example at each width against the embedded server. All 57 classifications matched the corpus, with 4 safe, 5 suspicious and 10 blocked at each width. Back navigation and retry after a simulated disconnect passed.
- Cross-compiled the CLI for Darwin, Linux and Windows on amd64 and arm64 with CGO_ENABLED=0. Only the host binary was exercised natively. Browser checks used Chrome at 1440×900, 360×720 and 320×720.
- Built the six release binaries with `-trimpath -ldflags="-s -w"` and verified all six entries using `shasum -a 256 -c checksums.txt`. The macOS arm64 CLI displayed the log subcommand options.
- Anonymous HEAD https://github.com/rejisterjack/sieve returned HTTP 200. This verifies repository visibility only.
- `curl -sS -D - -o /dev/null https://sieve.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED`

## Outstanding acceptance

Restore the demo rewrite, verify health, safe and blocked fixture responses and confirm durable logging on the chosen host if retention is needed.

- Pattern matching has false positives and false negatives. The fixture results measure this corpus only. The default container log is ephemeral. Alert delivery is best effort and bounded.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.

[Feature evidence](PROJECT_STATUS_REPORT.md) · [Task list](IMPLEMENTATION_PLAN.md)

## Latest release evidence

[Production readiness](PRODUCTION_READINESS.md) · [Feature matrix](FEATURE_TEST_MATRIX.md) · [Release checklist](RELEASE_CHECKLIST.md)
