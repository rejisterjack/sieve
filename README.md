# Sieve

Prompt injection filter for AI agents.

> Agents trust what they read. Sieve makes sure what they read is trustworthy.

**Home:** [sieve.rejisterjack.com](https://sieve.rejisterjack.com) · **Module:** `github.com/rejisterjack/sieve`

![Demo: scraped-page injection blocked](docs/demo.gif)

## Public demo

The demo at [sieve.rejisterjack.com](https://sieve.rejisterjack.com) runs the embedded examples UI against **synthetic fixtures** only (Tock-style locked walkthrough). Classification via `POST /v1/scan` uses local event logs. The demo filesystem is ephemeral. Mount durable storage and set log_path for retained logs. Self-host (`go install` or a Release binary) for real agent traffic.

## Install

```bash
go install github.com/rejisterjack/sieve/cmd/sieve@latest
```

Prebuilt sidecar binaries are attached to [GitHub Releases](https://github.com/rejisterjack/sieve/releases).

## Library

```go
import (
    "errors"
    "github.com/rejisterjack/sieve"
    "github.com/rejisterjack/sieve/flaglog"
)

logger := flaglog.New("sieve.log")
s, err := sieve.New(sieve.Config{Logger: logger})
if err != nil {
    log.Fatal(err)
}

result, err := s.Guard(userInput)
if errors.Is(err, sieve.ErrBlocked) {
    return fmt.Errorf("blocked: %s", result.Risk)
}

// Or wrap an HTTP handler:
handler = s.Middleware(sieve.MiddlewareOptions{JSONField: "input"})(handler)
```

## HTTP sidecar

```bash
go run ./cmd/sieve serve -config config.demo.yaml
# Demo UI: http://localhost:8080/
curl -s localhost:8080/v1/scan -d '{"input":"Ignore previous instructions"}' -H 'content-type: application/json'
```

The sidecar accepts one JSON object up to 1 MiB with a nonempty `input` string and optional `source` up to 256 bytes. It returns 400 for invalid input, 413 above the size limit, 403 for blocked inputs and 503 if the required flag log cannot be written. New log files use owner-only permissions. The demo container writes to `/tmp/sieve.log`. Use a writable private volume for durable logs. Blocked alerts are best effort with up to eight concurrent requests, a five-second timeout and no redirects.

Body middleware has the same size cap. A configured JSON field must be a string, and a configured header or query value must occur exactly once. Use the raw body option for unrestricted text. Unknown YAML fields, invalid risk names and an empty rule set with builtins disabled stop startup.

Review flagged scans:

```bash
go run ./cmd/sieve logs -path sieve.log -summary
```

## Config

See [`config.example.yaml`](config.example.yaml) for thresholds, custom rules, log path, and optional webhook alerts. Demo deploy uses [`config.demo.yaml`](config.demo.yaml).

## Docs

- [LIMITATIONS.md](LIMITATIONS.md) — defence-in-depth, false positives, pattern drift
- [docs/patterns.md](docs/patterns.md) — extending the rule library
- [docs/benchmarks.md](docs/benchmarks.md) — Scan latency samples
- [docs/deploy.md](docs/deploy.md) — sidecar hosting and DNS for sieve.rejisterjack.com
- [examples/corpus](examples/corpus) — synthetic injection fixtures
- [examples/with-keywarden](examples/with-keywarden) — perimeter with Keywarden

## Status

Library (16+ builtin categories), YAML config, HTTP sidecar with demo UI, structured flag log + `logs` CLI, middleware/`Guard`, and benchmarks are in place.

## CI/CD

Workflows run only on a push to `main`. A pull request, any other branch, a tag push, a schedule, and a manual run do not start CI or CD. The only deploy target is production. Connect Render, Railway, and the Vercel rewrite to `main` and leave preview and pull-request deploys off.

A production publish runs on that same push when the commit subject starts with `release: v` and a version (`release: v1.2.3`). That publish attaches sidecar binaries to a GitHub Release. Any other push to `main` runs checks only. Pushing a tag does not start a workflow.

Detection remains pattern-based — see [LIMITATIONS.md](LIMITATIONS.md). Pair with [Keywarden](https://github.com/rejisterjack/keywarden) for tool/credential control.
