# Sieve production readiness

**Local suite passed. Public release on hold.** Local run on macOS arm64, 30 December 2026. Tested commit `69fed46abb4147349e32df9097f4121a7b95c2be`.

The homepage returned HTTP 402 with DEPLOYMENT_DISABLED. Verify the project restriction with the hosting provider before promotion.

[Feature matrix](FEATURE_TEST_MATRIX.md) · [Performance](PERFORMANCE_REPORT.md) · [Release checklist](RELEASE_CHECKLIST.md) · [Machine-readable evidence](release-readiness.json)

## Scope

The matrix covers 8 historical features and 8 implementation tasks. 7 rows have local evidence, 0 need additional review and 1 need external verification.

27 Go top-level tests passed under the race detector, with zero test skips. An independent process submitted 200 requests to the built binary with ten client threads. It confirmed 100 distinct flagged events after shutdown and reopened the log through both CLI output modes.

## Reproduce locally

Go 1.27.5, staticcheck, govulncheck, shasum and Python 3. Install Git, Bash, Python 3 and actionlint. Ensure the required loopback ports are free and provision disposable services only.

Run `scripts/verify-release.sh all` from the repository root at the intended commit. The runner uses committed sources. Check the printed result location, confirm the commit, require a zero exit and inspect each step for skipped cases. Keep raw logs private and redact credentials before sharing evidence.

Run `python3 scripts/check-release-evidence.py` to check references and summary counts. The workflow runs this consistency check after checkout. It does not retest the product or authorize publication.

Use `quick` for rapid feedback, `full` for integration, `release` for packaging or publication checks, `performance` for measurements and `all` for the combined run. See [`scripts/verify-release.sh`](../../scripts/verify-release.sh) for the exact selection. Keep toolchain caches separate from test data and avoid overlapping runs sharing fixed ports.

## Recorded results

Statements 85.6%. Go race profile across all selected packages using `-coverpkg=./...`. Separate subprocesses and browser runs do not contribute.

Full coverage targets, the 60-minute workload and the complete platform matrix remain unproven. Timings below are individual step durations. Zero seconds can mean a sub-second command.

| Step | Seconds | Exit |
| --- | --- | --- |
| `workflows` | 0 | 0 |
| `modules` | 0 | 0 |
| `tidy` | 0 | 0 |
| `vet` | 2 | 0 |
| `unit` | 4 | 0 |
| `static` | 2 | 0 |
| `race` | 5 | 0 |
| `check-skips` | 0 | 0 |
| `coverage` | 0 | 0 |
| `binary` | 2 | 0 |
| `sidecar` | 0 | 0 |
| `demo` | 2 | 0 |
| `advisory` | 6 | 0 |
| `sieve_linux_amd64` | 1 | 0 |
| `sieve_linux_arm64` | 2 | 0 |
| `sieve_darwin_amd64` | 1 | 0 |
| `sieve_darwin_arm64` | 2 | 0 |
| `sieve_windows_amd64.exe` | 1 | 0 |
| `sieve_windows_arm64.exe` | 2 | 0 |
| `benchmark` | 16 | 0 |

## Local artifact identity

| Local file | SHA-256 |
| --- | --- |
| `sieve` | `73470d2cda4c1bb575e98064340adfb9d6ca8ed20c957e0587996d93f91ba08a` |
| `sieve_darwin_amd64` | `f628d4a5e435e3f60b807e46c27ba215032110b84084498f8e4cfc0fe1a76f21` |
| `sieve_darwin_arm64` | `2d1dfd08dbc2d5470a18d96807edec5717029f7d26f2cb84f6a601f7a98c3f17` |
| `sieve_linux_amd64` | `8d7dccc09c8061328f1718006d6d82472b765f40d7394689b54ff5b9384ceec5` |
| `sieve_linux_arm64` | `cc1f2d4b030c58c2a02c70fc7ccbb80ace88bb967effa257a38d6ed4075653da` |
| `sieve_windows_amd64.exe` | `09b72bf13100cdcdc87eafe8835ea276c4db7f9771ee095e1b2cf694cbc8dc37` |
| `sieve_windows_arm64.exe` | `4f61af8cd009026e1a65503b893eff8cb38df199a24847c0351b69b7bf4da003` |

## External checks

| UTC | Read-only GET | HTTP | Provider response |
| --- | --- | --- | --- |
| 2026-12-30T13:21:58+00:00 | https://sieve.rejisterjack.com/ | 402 | x-vercel-error: DEPLOYMENT_DISABLED |

Confirm the hosted sidecar rewrite and demo, safe and blocked decisions, log retention and webhook behavior. Accuracy on the local corpus does not establish universal classification accuracy.

## Recovery

Restore the previous configuration and sidecar together. Reopen the persisted log and compare representative corpus results before forwarding traffic.

For earlier results and environment-specific limits see [release verification](RELEASE_VERIFICATION.md). The read-only checks above reflect the last observed public deployment. No publication, migration of live data or release approval follows from a local run.
