# Getting help with Sieve

Start with the [setup guide](README.md#install). [Detection limits](LIMITATIONS.md) · [Custom patterns](docs/patterns.md) · [Benchmarks](docs/benchmarks.md)

## Choose a channel

| Situation | Where to go |
| --- | --- |
| Setup question | Search [open and closed issues](https://github.com/rejisterjack/sieve/issues?q=is%3Aissue) or [ask a question](https://github.com/rejisterjack/sieve/issues/new?template=question.yml). |
| Missing instructions | [Report a documentation issue](https://github.com/rejisterjack/sieve/issues/new?template=documentation.yml) with the affected page and step. |
| Reproducible failure | [File a bug report](https://github.com/rejisterjack/sieve/issues/new?template=bug_report.yml) with a version and a small example. |
| Missing behavior | [Request a feature](https://github.com/rejisterjack/sieve/issues/new?template=feature_request.yml) and explain how to test it. |
| Possible security issue | [Report it privately](https://github.com/rejisterjack/sieve/security/advisories/new). See the [security policy](SECURITY.md). |

## Prepare an example

Name the entry point, expected classification, observed classification and blocking threshold. Use a short synthetic example and the minimal rule set.

Use separate test data. Remove raw production prompts, customer inputs, log files, callback URLs, authentication headers and proprietary instructions. Review screenshots, terminal history and file names before posting.

The [verification record](docs/status/RELEASE_VERIFICATION.md) distinguishes local checks from hosted services. For a self-hosted outage, check the installed revision and deployment logs with your operator before sharing a sanitized reproduction.
