# Increment 1214 — Binary Object Sequence fixture and recovery audit

- Branch: `main`
- Status: Lexer test-fixture remediation committed; CI #3322 pending
- Scope: Correct malformed extended BOS headers and recovery fixtures that were exercising the wrong byte offsets or failure modes.

## Plan
- [x] Audit every extended BOS header builder in `lexer/lexer_test.go` for top-level-count byte placement.
- [x] Correct extended header top-level-count writes from bytes [1:3] to the format-defined [2:4] region for BE/LE and native-real variants.
- [x] Correct extended-header fixture used by the BOS fuzz generator.
- [x] Fix declared-size truncation test: previous normal-header branch included the full payload before appending a truncated copy, so it could not test truncation.
- [x] Fix truncated-payload recovery fixture: explicitly declare an eight-byte payload while supplying seven bytes.
- [x] Fix short extended-header recovery fixtures so the post-header integer begins at the intended offset.
- [x] Correct homogeneous-array recovery expectations for whitespace consumed before the next integer.
- [x] Correct BOS repeated-system-name follow-up token expectation: `/after` is a LiteralName.
- [x] Correct BOS array-reference/string-data fixtures so their references are within the sequence byte range but extend beyond the object-record region.
- [x] Align extended declared-size preflight error expectation with the scanner's explicit input-size guard.
- [x] Keep all Lexer tests in the existing `lexer/lexer_test.go`; no new test files.
- [ ] Verify latest CI #3322 gofmt and Lexer test results.
- [ ] Review any remaining BOS failures after the corrected fixtures execute.
- [ ] Re-run full suite, Lexer/Parser 100.0% coverage, race, fuzz, and vet.

## Findings
- Several extended BOS test helpers wrote the 16-bit top-level count at bytes [1:3], overlapping the leading zero marker. The scanner's extended format reads the count from bytes [2:4] after the type byte. This invalidated reference-boundary, object-record/string-data, extreme-length, and fuzz fixtures.
- The declared-size cursor test appended a truncated payload to a normal BOS source that already contained the complete payload.
- The recovery fixture computed the declared total size from the seven supplied bytes, causing a decode bounds error instead of a truncated payload error.
- Short extended-header recovery fixtures omitted one zero byte, so the intended first digit was consumed as header data.
- The string-data reference tests used offsets beyond the complete payload rather than offsets that specifically crossed the object-record boundary.
- The scanner intentionally rejects an extended total length larger than the complete input at its preflight check; the test now expects that precise error.

## Validation
- [x] Fixture corrections committed to `main`.
- [ ] Latest CI #3322 pending. No new test-pass claim.
