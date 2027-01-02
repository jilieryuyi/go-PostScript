# Increment 976 — consolidate BOS resolver preflight regressions

- [x] Consolidate the new later-root unsupported-type case into the existing Parser BOS preflight regression instead of keeping a duplicate standalone test.
- [x] Keep both malformed-payload and unsupported-type variants in one table-driven regression, asserting zero resolver callbacks and unchanged Parser state for each.
- [x] Preserve test grouping in the existing `parser/parser_test.go`; no new test file.
- [ ] Inspect Go CI #2986 failure details, including test and 100% statement-coverage output; fix only confirmed code/test regressions.
- [ ] Inspect Runner Diagnostic #2600 and correlate its findings with Go CI.
- [ ] Re-run current-HEAD Go CI after fixes; verify format, full tests, Lexer/Parser coverage, race, fuzz, and Vet.
- [x] Update the plan, status, and log with commit references and pending validation state.

## Rationale

The existing `TestBOSPreflightRejectsMalformedLaterObjectsBeforeResolverSideEffects` already covers the same invariant with a malformed integer payload. The new unsupported-type case is useful as a second malformed-record shape, but should be table-driven within the existing regression rather than a separate near-duplicate test.

## Verification

Go CI #2986 on the pre-consolidation HEAD: formatting passed; tests, 100% statement-coverage enforcement, and race detector failed; lexer fuzz passed; parser-source fuzz was still running at last inspection; remaining checks pending. Job-log download returned BlobNotFound while the workflow was active, so exact failure details remain pending. Runner Diagnostic #2600 remained queued.
