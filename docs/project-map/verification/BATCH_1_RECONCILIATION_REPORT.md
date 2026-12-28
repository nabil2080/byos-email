# Batch 1 Reconciliation Report

## Scope and preservation

This bounded reconciliation used the saved inventory, plan, results, Explorer metadata, and four preserved test outputs. Git status was inspected first. The worktree already contained modified and untracked files; none were reset, cleaned, stashed, or discarded. No application, schema, migration, Docker, or running-service changes were made.

## Component reconciliation

The results data contains 25 entries corresponding to the 25 original inventory items. Current classifications are:

| Classification | Count |
|---|---:|
| IMPLEMENTED_VERIFICATION_STALE | 17 |
| PARTIALLY_IMPLEMENTED | 5 |
| BLOCKED | 2 |
| NOT_IMPLEMENTED | 1 |
| Still UNKNOWN | 0 |

This is a reconciliation of recorded source review, not evidence that all 25 received functional verification. The result records mark 7 items EXECUTED, 14 NOT_EXECUTED, and 4 BLOCKED. Historical evidence and source references are recorded per item in `data/verification-results.json`; stale classifications remain stale and were not upgraded based on unrelated tests.

The 7 recorded executed items are webmail-tests, security-tests, storage-encryption, go-tests, inbound-bridge, mail-router, and dns. The 14 not executed are compose, postgres, redis, minio, mail-stack, migration-tool, html-rendering, email-quality, s3-storage, message-api, monitoring, operations, local-launch, and production-platform. The four blocked are rust-tests, browser-tests, release-acceptance, and oauth-provider. Component-specific call-site and source-path evidence should be read from each result record and its references; test totals must not be generalized to unrelated components.

## Test output reconciliation

The preserved records identify these commands and counts:

| Run | Command | Recorded cases | Coverage boundary |
|---|---|---:|---|
| WEB-UNIT-01 | `npm.cmd test` | 735 passed, 0 failed | Webmail test suite; records associate it with webmail, security, and storage-encryption items. |
| GO-INBOUND-01 | `go test . -run '^TestNormalizeSMTPAddress$' -count=1` | 1 passed, 0 failed | One inbound-bridge test. |
| GO-ROUTER-01 | `go test . -run '^TestPhase1_MessageID_CasePreservationAndCleaning$' -count=1` | 1 passed, 0 failed | One mail-router test. |
| GO-DNS-01 | `go test . -run '^TestBuildExpectedDNSRecords$' -count=1` | 1 passed, 0 failed | One DNS test. |

The arithmetic total is 738 passing and 0 failing. `-count=1` prevents Go test-result reuse for the three Go commands. The existing records do not establish a skipped-test count for the Webmail run; the full output must be consulted for any skip markers. The Webmail output is 146,942 bytes; the three Go outputs are 76, 130, and 92 bytes. Raw output files are under `evidence/`. These runs do not cover every investigated component, and the three Go selections each execute one named test.

## Explorer browser validation

Interactive validation is UNTESTED. The previous browser session displayed the older status page, and the browser tool subsequently returned the exact limitation: `Local browser access is unavailable for this chat`. No browser automation dependency was installed and no screenshot was created for this reconciliation.

A local HTTP check previously recorded HTTP 200 for `/` and `/app.js`; the script response contained dashboard and filter markers. That does not establish browser rendering, filter behavior, component search/details, link correctness, console cleanliness, network cleanliness, or mobile layout. Those checks remain outstanding.

## Credential-output incident

The existing finding records two inspection outputs that contained local development fallback values: one from `infra/docker-compose.yml` and one from `services/api/domains.go`. Values are intentionally not reproduced here. The inspection outputs were transient tool output; the finding says values were not copied into persistent report or Explorer data. Git status shows no staged paths at the time of inspection. This establishes no commit from the current index, but does not prove whether prior repository history or external logs contain the output. The incident was limited to local development fallback values as identified by the finding; production exposure was not observed. No credential was changed.

## Remaining unknowns and next batch

No original inventory entry remains UNKNOWN. Fourteen items remain without an executed test run, four are blocked, and the project still has untested runtime and integration behavior. No newly discovered item was silently substituted for an original inventory item. The crypto compatibility investigation remains a source-level concern with runtime reproduction UNTESTED.

Recommended next batch: a narrowly scoped, read-only validation of local launch and service health using an explicitly approved disposable environment, followed by targeted verification of message API and storage routing. Before any service-dependent test, confirm environment isolation and avoid existing BYOS resources. Do not treat the current unit-test count as functional acceptance.

## Evidence references

- `UNKNOWN_INVENTORY.md`
- `VERIFICATION_PLAN.md`
- `EVIDENCE_REGISTER.md`
- `CONFIRMED_FINDINGS.md`
- `data/unknown-inventory.json`
- `data/verification-plan.json`
- `data/verification-results.json`
- `../explorer/data/components.json`
- `evidence/api-dns-unit-output.txt`
- `evidence/inbound-bridge-unit-output.txt`
- `evidence/mail-router-unit-output.txt`
- `evidence/webmail-unit-output.txt`
