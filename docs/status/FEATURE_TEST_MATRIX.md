# Sieve feature verification

Local run on macOS arm64, 30 December 2026. Tested commit `69fed46abb4147349e32df9097f4121a7b95c2be`.

The matrix covers 8 historical features and 8 implementation tasks. 7 rows have local evidence, 0 need additional review and 1 need external verification.

Use the row IDs with [the JSON index](feature-test-matrix.json). Source pointers are zero-based JSON indices in [the audit](project-status.json). Each row links to a relevant suite, implementation check or manual inspection target. A shared suite can cover several rows. Passing it does not establish all feature acceptance criteria.

## Feature index

| ID | Feature | Task IDs | Implementation sample | Test or inspection | Review |
| --- | --- | --- | --- | --- | --- |
| sieve-001 | Classify normalized inputs using built-in and custom rules | sieve-01 | [`sieve.go`](../../sieve.go), [`normalize.go`](../../normalize.go) | [`normalize_test.go`](../../normalize_test.go), [`corpus_test.go`](../../corpus_test.go), [`sieve_test.go`](../../sieve_test.go) | local evidence |
| sieve-002 | Reject invalid rule and threshold configuration | sieve-02 | [`config.go`](../../config.go), [`sieve.go`](../../sieve.go) | [`config_test.go`](../../config_test.go), [`errors_test.go`](../../errors_test.go) | local evidence |
| sieve-003 | Bound requests and require configured input | sieve-03 | [`middleware.go`](../../middleware.go) | [`middleware_test.go`](../../middleware_test.go) | local evidence |
| sieve-004 | Record flagged events and expose logging failures | sieve-04 | [`flaglog/flaglog.go`](../../flaglog/flaglog.go), [`Dockerfile`](../../Dockerfile) | [`flaglog/read_test.go`](../../flaglog/read_test.go), [`sieve_log_test.go`](../../sieve_log_test.go), [`scripts/sidecar_smoke.py`](../../scripts/sidecar_smoke.py) | local evidence |
| sieve-005 | Serve classification and restrict outbound alerts | sieve-05 | [`internal/httpapi/server.go`](../../internal/httpapi/server.go), [`cmd/sieve/main.go`](../../cmd/sieve/main.go) | [`internal/httpapi/concurrent_test.go`](../../internal/httpapi/concurrent_test.go), [`internal/httpapi/routes_test.go`](../../internal/httpapi/routes_test.go), [`internal/httpapi/server_test.go`](../../internal/httpapi/server_test.go), [`scripts/sidecar_smoke.py`](../../scripts/sidecar_smoke.py) | local evidence |
| sieve-006 | Make fixture results and recovery accessible on phones | sieve-06 | [`internal/httpapi/demo/index.html`](../../internal/httpapi/demo/index.html) | [`internal/httpapi/concurrent_test.go`](../../internal/httpapi/concurrent_test.go), [`internal/httpapi/routes_test.go`](../../internal/httpapi/routes_test.go), [`internal/httpapi/server_test.go`](../../internal/httpapi/server_test.go), [`scripts/sidecar_smoke.py`](../../scripts/sidecar_smoke.py) | local evidence |
| sieve-007 | Verify scan benchmarks and sidecar builds | sieve-07 | [`docs/benchmarks.md`](../../docs/benchmarks.md), [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) | [`sieve_bench_test.go`](../../sieve_bench_test.go), [`scripts/verify-release.sh`](../../scripts/verify-release.sh) | local evidence |
| sieve-008 | Restore the public site | sieve-08 | [`README.md`](../../README.md) | [`scripts/sidecar_smoke.py`](../../scripts/sidecar_smoke.py) | external required |

## Task cross-reference

Use [the plan](IMPLEMENTATION_PLAN.md) for ordering and acceptance criteria. Inferred work is mapped to its affected features. For results, read [the verification notes](RELEASE_VERIFICATION.md) and [Production readiness](PRODUCTION_READINESS.md).

| Task | Deliverable | Related features |
| --- | --- | --- |
| sieve-01 | Classify normalized inputs using built-in and custom rules | sieve-001 |
| sieve-02 | Reject invalid rule and threshold configuration | sieve-002 |
| sieve-03 | Bound requests and require configured input | sieve-003 |
| sieve-04 | Record flagged events and expose logging failures | sieve-004 |
| sieve-05 | Serve classification and restrict outbound alerts | sieve-005 |
| sieve-06 | Make fixture results and recovery accessible on phones | sieve-006 |
| sieve-07 | Verify scan benchmarks and sidecar builds | sieve-007 |
| sieve-08 | Restore the public site | sieve-008 |
