# Sieve project status

2026-12-30 · dev · baseline `52f65ab`

## 1. Project overview

| Area | Implementation |
| --- | --- |
| Product | Pattern-based risk classifier, Go middleware, HTTP sidecar and fixture viewer |
| Runtime and dependencies | Go 1.27.3 minimum with yaml.v3 for configuration and standard library HTTP, JSON and regular expressions |
| Entry points | sieve.go library and cmd/sieve/main.go serve and logs commands |

## 2. Folder map

- Root Go files implement scanning, normalization, risk thresholds, configuration and middleware.
- cmd/sieve starts the service and queries event logs. flaglog stores and summarizes flagged events.
- internal/httpapi serves the scan API and embedded demo. examples contains the synthetic corpus and integrations.
- docs contains operations, patterns and benchmarks. edge contains the public rewrite. .github/workflows tests and packages the CLI.

## 3. Product phases

### Core

- Classify normalized inputs using built-in and custom rules
- Reject invalid rule and threshold configuration

### Workflow

- Bound requests and require configured input
- Record flagged events and expose logging failures
- Serve classification and restrict outbound alerts
- Make fixture results and recovery accessible on phones

### Release

- Verify scan benchmarks and sidecar builds
- Restore the public site

## 4. Verification results

- Passed `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build ./cmd/sieve`, `govulncheck ./...`. 21 top-level Go tests passed with no skips. No reachable vulnerabilities reported by govulncheck.
- `go test -run '^$' -bench=BenchmarkScan -benchtime=300ms -benchmem .` passed for safe, blocked and scraped HTML inputs. Timings vary with machine load.
- `docker build -t sieve:smoke .` and loopback container test passed. Health and examples loaded, POST /v1/examples/scraped_page/scan returned 403 and `/sieve logs -path /tmp/sieve.log -summary` showed exactly one blocked event.
- Chrome scanned every example at each width against the embedded server. All 57 classifications matched the corpus, with 4 safe, 5 suspicious and 10 blocked at each width. Back navigation and retry after a simulated disconnect passed.
- Cross-compiled the CLI for Darwin, Linux and Windows on amd64 and arm64 with CGO_ENABLED=0. Only the host binary was exercised natively. Browser checks used Chrome at 1440×900, 360×720 and 320×720.
- Built the six release binaries with `-trimpath -ldflags="-s -w"` and verified all six entries using `shasum -a 256 -c checksums.txt`. The macOS arm64 CLI displayed the log subcommand options.
- Anonymous HEAD https://github.com/rejisterjack/sieve returned HTTP 200. This verifies repository visibility only.
- `curl -sS -D - -o /dev/null https://sieve.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED`

## 5. Feature status

| Feature | Phase | Status | Evidence | What's missing |
| --- | --- | --- | --- | --- |
| Classify normalized inputs using built-in and custom rules | Core | ✅ Done | `sieve.go:184`, `normalize.go:20`, `corpus_test.go:12`, `sieve_test.go:5` | Local criteria passed |
| Reject invalid rule and threshold configuration | Core | ✅ Done | `config.go:32`, `config_test.go:9`, `sieve.go:80` | Local criteria passed |
| Bound requests and require configured input | Workflow | ✅ Done | `middleware.go:15`, `middleware_test.go:12` | Local criteria passed |
| Record flagged events and expose logging failures | Workflow | ✅ Done | `flaglog/flaglog.go:13`, `flaglog/read_test.go:11`, `internal/httpapi/server_test.go:61`, `Dockerfile:3` | Local criteria passed |
| Serve classification and restrict outbound alerts | Workflow | ✅ Done | `internal/httpapi/server.go:100`, `internal/httpapi/server_test.go:79`, `cmd/sieve/main.go:22` | Local criteria passed |
| Make fixture results and recovery accessible on phones | Workflow | ✅ Done | `internal/httpapi/demo/index.html:1`, `internal/httpapi/server_test.go:23` | Local criteria passed |
| Verify scan benchmarks and sidecar builds | Release | ✅ Done | `sieve_bench_test.go:10`, `docs/benchmarks.md:1`, `.github/workflows/ci.yml:1`, `.github/workflows/release.yml:1` | Local criteria passed |
| Restore the public site | Release | 🛑 Broken | `README.md:7`, `curl -sS -D - -o /dev/null https://sieve.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED` | The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check. |

## 6. Completion summary

7 local acceptance groups passed. One public check failed. Counts cover the groups below and do not measure feature completeness by percentage.

## 7. Critical path

Classify normalized inputs using built-in and custom rules → Reject invalid rule and threshold configuration → Bound requests and require configured input → Record flagged events and expose logging failures → Serve classification and restrict outbound alerts → Make fixture results and recovery accessible on phones → Verify scan benchmarks and sidecar builds → Restore the public site

**Blocked** — The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check. Restore the demo rewrite, verify health, safe and blocked fixture responses and confirm durable logging on the chosen host if retention is needed.

## 8. Assumptions and limitations

- Pattern matching has false positives and false negatives. The fixture results measure this corpus only. The default container log is ephemeral. Alert delivery is best effort and bounded.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.
