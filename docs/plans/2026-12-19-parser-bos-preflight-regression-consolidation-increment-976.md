# Increment 976 — consolidate BOS resolver preflight regressions

- [ ] Consolidate the new later-root unsupported-type case into the existing Parser BOS preflight regression instead of keeping a duplicate standalone test.
- [ ] Keep both malformed-payload and unsupported-type variants, asserting zero resolver callbacks and unchanged Parser state for each.
- [ ] Preserve test grouping in the existing `parser/parser_test.go`; do not add files.
- [ ] Inspect Go CI #2986 failure details, including test and 100% statement-coverage output; fix only confirmed code/test regressions.
- [ ] Inspect Runner Diagnostic #2600 and correlate its findings with Go CI.
- [ ] Re-run current-HEAD Go CI after fixes; verify format, full tests, Lexer/Parser coverage, race, fuzz, and Vet.
- [ ] Update the plan, status, and log with exact outcomes and commit references.

## Rationale

The existing `TestBOSPreflightRejectsMalformedLaterObjectsBeforeResolverSideEffects` already covers the same invariant with a malformed integer payload. The new unsupported-type case is useful as a second malformed-record shape, but should be table-driven within the existing regression rather than a separate near-duplicate test.

## Verification

Go CI #2986: test step failed and the 100% statement-coverage enforcement step failed; exact failure output pending retrieval. Formatting passed. Race/fuzz/Vet were not yet complete at the last inspection. Runner Diagnostic #2600 was queued.
