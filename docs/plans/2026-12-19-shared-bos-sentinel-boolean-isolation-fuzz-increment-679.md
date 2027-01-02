# Increment 679 — Shared BOS sentinel, boolean, and unsupported-type isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: extend shared malformed BOS leaf error-path isolation to remaining distinct validation branches not selected in increment 678.
- Existing tests already exercise individual malformed records. This increment adds graph-level fuzz coverage where two roots converge on one invalid leaf.
- Test placement: append to existing `parser/parser_test.go`; do not create a new test file.
- Cases: null/mark payload and length metadata, boolean payload/length metadata, encoded system-name sentinel metadata, and unsupported object type.
- Acceptance:
  - [x] Bounded fuzz selector covers each case with deterministic seeds.
  - [x] Assert exact SyntaxError message and source position for both converging roots.
  - [x] Preserve caller-owned true/false path marks on failure and retry.
  - [x] Parse an independent valid sibling after failures.
  - [x] Verify deterministic retry.
  - [x] Keep tests in the existing parser test file; no production changes unless a real defect is found.
  - [x] Update plan, development log, and status.
  - [x] Record local/CI execution accurately; CI failure or absence does not block continued work.

- Implementation: `FuzzBinaryObjectNodeSharedSentinelBooleanAndUnsupportedIsolation` in `parser/parser_test.go`.
- Six classes: null length, mark payload, boolean length, boolean payload, immediately-evaluated encoded-name sentinel metadata, and unsupported object type.
- Validates identical shared-root errors, exact source positions, caller path-map restoration, independent scalar success, and deterministic retry.
- No production code changes; no new test file.
- Test commit: `c5522f45cd0494fb462a54814f7c715ccaed4834`.
- Static review complete. Local gofmt, focused/full Go tests, active fuzzing, race, vet, and coverage have not been executed; no pass is claimed.
- Push workflow lookup for this test commit returned no workflow runs.
