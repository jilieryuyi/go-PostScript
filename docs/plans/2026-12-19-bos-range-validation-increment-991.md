# Increment 991 — BOS array-reference range validation priority

- [x] Re-read latest `main` and inspect CI #3045's Parser failure diagnostics.
- [x] Confirm the negative-range regression already exists in the consolidated `parser/parser_test.go` and now asserts the intended error precedence.
- [x] Fix `binaryObjectNodeWithResolverBudget`: reject negative `Offset`/`Length` immediately after decoding the Type 9 reference, before comparing optional BOS length metadata.
- [x] Preserve the validation contract: malformed negative ranges must be rejected before cycle short-circuit, depth checks, or path mutation.
- [ ] Verify the change in the CI run triggered by commit `88bae0de2a247e015a70578d2a263a96a51cc94d`.
- [ ] Continue Parser BOS depth/path/resolver failures from the newest diagnostic artifact; avoid weakening assertions to accommodate incorrect behavior.
- [ ] Track remaining Lexer binary-sequence and Object/VM failures as separate modules and fix them in focused increments.
- [ ] Confirm Parser statement coverage from a completed coverage artifact before marking the 100% goal complete.

## Evidence and implementation

- Baseline Go CI #3045 (Run `50505397347`) showed extensive failures across lexer, object, parser, and vm. Parser-specific diagnostics included negative Type 9 range validation taking the metadata-mismatch branch before negative-range validation.
- Existing regression `TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts` expects the negative range error to win even when optional metadata cannot represent the negative payload length.
- Production change: `parser/parser.go`, Type 9 validation now checks `ref.Offset < 0 || ref.Length < 0` before comparing `obj.Length` with `ref.Length`.
- Commit: `88bae0de2a247e015a70578d2a263a96a51cc94d`.
- No local Go test execution is claimed. CI #3047 was still queued when checked; the new code commit triggers its own CI run.

## CI baseline details

- Go CI #3045: gofmt passed; `go test ./...` failed; Lexer coverage 690/690 (100%); Parser coverage 660/661 (99.8487%); three fuzz jobs and `go vet` passed.
- Race step failed, but the log did not contain `WARNING: DATA RACE`; no data race is established.
- Diagnostic artifact was downloaded and inspected; this increment's fix is based on a concrete Parser assertion and code-path ordering, not a speculative change.