# Sieve release checklist

**Hold public release.** Local run on macOS arm64, 30 December 2026. Tested commit `69fed46abb4147349e32df9097f4121a7b95c2be`.

## Local evidence

- [x] Run the local all-mode suite at the recorded revision and check all 20 step results.
- [x] Run the corpus concurrently through the HTTP server. Send 200 mixed requests to the built sidecar, stop it and reopen the 100 distinct flag events with the CLI.
- [x] Record local measurements and link the feature and task evidence.

## Before promotion

- [ ] Run `scripts/verify-release.sh all` from the repository root at the intended commit. The runner uses committed sources. Check the printed result location, confirm the commit, require a zero exit and inspect each step for skipped cases. Keep raw logs private and redact credentials before sharing evidence.
- [ ] Require 85% line coverage overall, 95% for critical modules and 90% branch coverage. Review uncovered error and recovery paths separately.
- [ ] Complete the [performance exercise](PERFORMANCE_REPORT.md) and supported-platform matrix. Record manual accessibility and device results for any user interface.
- [ ] Review every outstanding [feature gate](FEATURE_TEST_MATRIX.md). Confirm dependency and secret checks, restricted permissions and log redaction.
- [ ] Rehearse recovery with synthetic data. Restore the previous configuration and sidecar together. Reopen the persisted log and compare representative corpus results before forwarding traffic.

## Hosted acceptance

- [ ] The homepage returned HTTP 402 with DEPLOYMENT_DISABLED. Verify the project restriction with the hosting provider before promotion.
- [ ] Confirm the hosted sidecar rewrite and demo, safe and blocked decisions, log retention and webhook behavior. Accuracy on the local corpus does not establish universal classification accuracy.
- [ ] Confirm the approved commit, migration state and artifact hashes against protected CI evidence. Verify public TLS, expected response bodies, unauthenticated rejection and a reversible synthetic journey.
- [ ] Trigger an alert in the test environment and verify receipt and ownership. Record dashboard links, previous deployment ID, backup time and measured recovery time.
- [ ] Require release-owner approval before switching traffic. Monitor errors, latency and integrity against baseline. Roll back on new authorization failures, missing writes or sustained service objective breaches. Repeat smoke tests after rollback.

## Sign-off record

Record the release owner, timestamp, reviewed SHA, build URL, artifact digests, rollback target, probe results and decision. Keep the gate closed while any required evidence is missing.

[Production readiness](PRODUCTION_READINESS.md)
