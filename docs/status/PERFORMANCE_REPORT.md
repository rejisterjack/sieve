# Sieve performance report

Local run on macOS arm64, 30 December 2026. Tested commit `69fed46abb4147349e32df9097f4121a7b95c2be`.

Safe text, blocked text and scraped HTML, including Go allocation counts.

| Operation | Samples in ns per operation | Median in ns |
| --- | --- | --- |
| `BenchmarkScanSafe` | 130534.0, 181790.0, 181450.0 | 181450.0 |
| `BenchmarkScanBlocked` | 254653.0, 277490.0, 285229.0 | 277490.0 |
| `BenchmarkScanScrapedHTML` | 1295807.0, 959407.0, 1440114.0 | 1295807.0 |

## Repeat and extend

Run `scripts/verify-release.sh performance` from a clean checkout. Archive the machine details and raw output. Repeat three times on an otherwise idle host using the same inputs and a known good revision. These local measurements include shared-machine effects. They do not establish production capacity.

## Sustained workload still required

Interleave benign, flagged and malformed documents across the server and middleware, then restart and read the persisted log. Compare decisions to the corpus and events to flagged IDs. Inspect queue drainage, allocation growth and sensitive content in logs.

Use disposable data. Record a cold baseline, warm up for five minutes and run for 60 minutes at the expected peak rate. Then ramp to twice that rate in a controlled environment and drain. Capture throughput, error counts, p50, p95 and p99 latency, CPU, memory and queue depth where applicable every minute. Compare steady state and recovery with the baseline. Stop on an integrity failure, growing backlog that fails to drain or a breached service objective. Record the workload, threshold, decision and raw trace for each supported platform.

[Release checklist](RELEASE_CHECKLIST.md) · [Production readiness](PRODUCTION_READINESS.md)
