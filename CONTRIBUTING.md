# Contributing to Sieve

Start with a [bug](https://github.com/rejisterjack/sieve/issues/new?template=bug_report.yml), [feature proposal](https://github.com/rejisterjack/sieve/issues/new?template=feature_request.yml) or [documentation correction](https://github.com/rejisterjack/sieve/issues/new?template=documentation.yml). Small fixes can go straight to a pull request. For a public interface or storage change, discuss the compatibility plan first.

Read the [code of conduct](CODE_OF_CONDUCT.md). Send suspected vulnerabilities through the [private channel](https://github.com/rejisterjack/sieve/security/advisories/new).

## Find the right code

| Path | Responsibility |
| --- | --- |
| [`sieve.go`](sieve.go) | Classification and risk policy |
| [`middleware.go`](middleware.go) | HTTP input extraction |
| [`internal/httpapi`](internal/httpapi) | Service and demo |
| [`flaglog`](flaglog) | Event records and summaries |
| [`examples/corpus`](examples/corpus) | Synthetic cases |

[Detection limits](LIMITATIONS.md) · [Custom patterns](docs/patterns.md) · [Benchmarks](docs/benchmarks.md)

## Work locally

Fork the repository, clone your fork and create a topic branch from the current `dev` branch. Use `git fetch upstream dev` after adding `https://github.com/rejisterjack/sieve.git` as the upstream remote. Keep generated builds, real data and credentials out of the diff.

Go 1.27.3 or later. Docker is optional for the sidecar smoke test.

```sh
go vet ./...
go test -race -count=1 ./...
go build ./...
go test -run '^$' -bench=BenchmarkScan -benchmem .
```

See the [verification guide](docs/status/RELEASE_VERIFICATION.md) for integration prerequisites and additional checks. For documentation changes, run the edited examples with synthetic inputs and follow the changed links.

## Test the change

Pair a flagged fixture with a similar benign example. Verify classification and the HTTP decision separately. Record benchmark changes, including allocations.

## Submit for review

1. Run `git diff --check` and inspect the staged files with `git diff --cached`.
2. Open a focused pull request against `dev`. Include the previous behavior, the new result and the commands you ran. State which checks still need another environment.
3. Explain how existing users can upgrade and roll back changes to configuration, data or public interfaces. Update the [changelog](CHANGELOG.md) for user-visible behavior.

Keep changes under the existing project license, [MIT](LICENSE). Maintainers handle promotion to `main` and publication.
