# Increment 986 — Align Resolver side-effect tests with whole-stream preflight

- [x] Audit Parser tests that expected Resolver callbacks before a later parse failure.
- [x] Update the late malformed BOS dictionary test: whole-stream preflight must reject the later invalid object before any Resolver callback.
- [x] Update the unterminated dictionary containing a nested BOS: the temporary no-Resolver traversal must detect the missing delimiter before invoking Resolver.
- [x] Update the top-level BOS roots test: a malformed later root must be detected before resolving an earlier root; the real Parser cursor remains untouched.
- [x] Keep Parse error identity/caching assertions and zero-side-effect assertions on repeated Parse calls.
- [x] Keep all regressions in parser/parser_test.go; no new test file.
- [x] Reviewed Go CI #3033 / Runner Diagnostic #2647; Go CI #3033 was cancelled without job logs, and a fresh Go CI #3036 plus Runner Diagnostic #2650 were triggered by the test commit.
- [ ] Verify focused/full Parser tests, gofmt, race, fuzz, Vet, and coverage from actual runner output; do not infer success.
- [x] Updated DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md with this increment and the latest CI evidence.

## Rationale

Increment 985 changed the failure-side-effect contract for Parser instances configured with a Resolver: the temporary complete parse traversal runs with Resolver nil and detects all later grammar/BOS failures before the real traversal starts. Therefore a failed Parse now performs zero Resolver callbacks, and the real Parser cursor/depth remain untouched for failures discovered in preflight. Existing tests still expected callbacks from earlier successfully parsed operands/roots and one test expected the real cursor to advance; those expectations contradicted the new contract.

## Implementation evidence

- Test update commit: 7c77535ef19603fe48827b22c15e64de5c3ec544.
- Follow-up test update commit: eb39a576892b0a264d45085cf8ce214457a85595.
- Updated regressions: late malformed BOS in a dictionary, unterminated dictionary containing nested BOS, and malformed later top-level BOS root after a valid earlier root.
- Successful resolver behavior remains covered by existing repeated-index-per-occurrence, depth-first ordering, literal/immediately-evaluated name, and shared-reference resolver tests.
- No production code changes in this increment; no new test file.

## Validation

- CI Go #3033 (Run 50503908467) and Runner Diagnostic #2647 (Run 50503908410) were still queued at the last check, with no job steps or logs.
- Local Go execution is unavailable. Focused/full tests, gofmt, race, fuzz, Vet, and coverage are not yet verified.
## Latest CI update

- Go CI #3033 (Run 50503908467) completed as cancelled with no steps/logs.
- Runner Diagnostic #2647 (Run 50503908410) remained queued at last check.
- Test commit eb39a576892b0a264d45085cf8ce214457a85595 triggered Go CI #3036 (Run 50504266794, pending) and Runner Diagnostic #2650 (Run 50504266751, queued). No test output is available yet.
- Follow-up: Go CI #3036 (Run 50504266794) was cancelled without logs; its test job rerun request was accepted. The newest main-line code commit 8ee3fae880f14b44d1cf1f465427f290f53e066e triggered Go CI #3037 (Run 50504332832, in progress) and Runner Diagnostic #2651 (Run 50504332759, queued).
## CI #3037 evidence (Run 50504332832, commit 8ee3fae)

- Formatting step passed.
- Main `go test` step was cancelled; this is not a passing or failing test result.
- Coverage collection steps completed, but the uploaded `parser.cover` contains only `mode: set` (no Parser statement entries), so Parser coverage is unavailable from this run and the 100% coverage enforcement step failed.
- Race detector step failed; its log endpoint returned BlobNotFound, so the cause is not established.
- Lexer grammar fuzz, Parser source grammar fuzz, Parser arbitrary-token-stream fuzz, and `go vet` all completed successfully.
- Runner Diagnostic #2651 remains queued without logs. A rerun of the Go CI test job was accepted; outcome pending.