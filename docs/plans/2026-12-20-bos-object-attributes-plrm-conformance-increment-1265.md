# Increment 1265 — BOS object attributes and reserved-field PLRM conformance

Date: 2026-12-20
Branch: `main`
Status: audit complete by source/spec inspection; no source change justified.

## Objective
Compare the BOS object-record decoder with the PostScript Language Reference, Third Edition, Section 3.12.2 (Binary Object Sequences), especially the literal/executable attribute, first-record tag, unused fields, per-type length/value interpretation, name encodings, and empty composite values. Avoid rejecting valid files based on undocumented assumptions.

## Plan and status
- [x] Read the PLRM BOS record layout and type/length/value table.
- [x] Verify the first record's second byte is retained as the sequence tag and subsidiary-record second bytes must be zero.
- [x] Verify literal/executable bit preservation for all supported object types and all four BOS token encodings.
- [x] Verify zero-required unused fields for null, integer length, boolean length, and mark.
- [x] Verify real fixed-point scale limits and IEEE/native-real selection against the representation definitions.
- [x] Verify name/system-name/immediately-evaluated-name handling, including signed -1 system-name sentinel and attribute semantics.
- [x] Verify empty string/array value-field handling against the zero-element reference interpretation and existing regression coverage.
- [x] Review malformed/undefined object type handling and all four byte-order/real-format variants.
- [x] Keep all existing tests grouped in `lexer/lexer_test.go`; no new test file.
- [x] Do not change production behavior without a concrete PLRM mismatch; none was established in this pass.
- [ ] Run gofmt, focused Lexer tests, `go test ./...`, 100% Lexer/Parser statement coverage, race, fuzz, and vet when a runner is available.
- [ ] Recheck queued CI #3396 (run `50565121521`) and repair any actual failures once steps/logs become available.

## Findings
- PLRM specifies the second byte as the sequence tag only for the first object; subsequent object bytes are reserved and zero. Implementation and grouped tests enforce this.
- The executable attribute is stored independently of the low-seven-bit type code. Existing tests exercise both attribute values for each supported object type and each token variant; Type 6 remains an immediately evaluated name independent of its attribute bit.
- Unused fields and invalid type/length/value combinations have existing rejection tests across BE, LE, BE-native-real, and LE-native-real token variants.
- Empty string and empty array references intentionally disregard the value field; existing tests cover arbitrary offsets including `0xffffffff`. No contrary zero-element restriction was found in the reviewed PLRM text.
- No implementation change or additional test was warranted by this audit.

## Validation constraints
- CI #3396 run ID `50565121521` remains pending/queued; job `156024275217` has no steps/logs. This is not a test pass or a code failure.
- The workflow uses same-ref `cancel-in-progress: true`; avoid new Go-source pushes while the runner remains queued.
- Documentation-only plan/status updates do not match the workflow's Go-source path filters.
- No local Go test execution result is available; do not claim tests, coverage, race, fuzz, or vet passed.
