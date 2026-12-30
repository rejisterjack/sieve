# Sieve

Check agent inputs for potential prompt injection using a Go library, HTTP middleware or standalone sidecar. Choose a blocking threshold and add rules for your application. [Pattern matching has limits](LIMITATIONS.md).

[Get started](#install) · [Contribute](CONTRIBUTING.md) · [Get help](SUPPORT.md) · [Changelog](CHANGELOG.md) · [Security](SECURITY.md)

**Reference site:** [sieve.rejisterjack.com](https://sieve.rejisterjack.com) · **Module:** `github.com/rejisterjack/sieve`

![Demo: scraped-page injection blocked](docs/demo.gif)

## Try the demo locally

From a checkout, run `go run ./cmd/sieve serve -config config.demo.yaml` and open [localhost:8080](http://localhost:8080/). The examples use synthetic fixtures. Classification via `POST /v1/scan` uses local event logs. The demo filesystem is ephemeral. Mount durable storage and set log_path for retained logs. Self-host (`go install` or a Release binary) for real agent traffic.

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

Publication requires the [CI checks](.github/workflows/ci.yml) to pass on the same main branch commit.

## Community

[Report a bug](https://github.com/rejisterjack/sieve/issues/new?template=bug_report.yml) · [Request a feature](https://github.com/rejisterjack/sieve/issues/new?template=feature_request.yml) · [Improve the docs](https://github.com/rejisterjack/sieve/issues/new?template=documentation.yml)

Read the [contribution guide](CONTRIBUTING.md) and [code of conduct](CODE_OF_CONDUCT.md). For sensitive findings, [report privately](https://github.com/rejisterjack/sieve/security/advisories/new).

[Release verification](docs/status/RELEASE_VERIFICATION.md) · [Project status](docs/status/PROJECT_STATUS_REPORT.md) · [MIT](LICENSE)
