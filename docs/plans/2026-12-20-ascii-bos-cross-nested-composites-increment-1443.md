# Increment 1443 — ASCII/BOS cross-nested composite source coverage

Date: 2026-12-20
Branch: `main`

## Goal
Exercise public `ParseSource` with ASCII arrays, BOS real arrays, dictionaries, and procedure bodies cross-nested in one source stream. Verify the AST preserves each composite boundary and source order across binary payload transitions.

## Planned work
- [x] Confirm Increment 1442 final CI #3634 (run `50617388994`) passed all required gates on source SHA `222052668fcc800c28b9ccfcbf30aea32518655b`.
- [x] Inspect current parser test helpers and composite AST conventions.
- [x] Archive this plan before source changes.
- [ ] Add one focused grouped integration test in `parser/parser_test.go`: an ASCII array containing a procedure with a dictionary whose value is an ASCII array containing a BOS IEEE-754 real array, followed by ASCII operands at inner and outer levels.
- [ ] Assert each composite kind and child ordering, decoded BOS numeric value, and exact BOS wrapper byte offsets.
- [ ] Assert parser resumes after the binary payload and parses the following ASCII siblings at both nesting levels.
- [x] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [x] Confirm all gates passed on the final source revision; no CI corrections were required.

## Constraints
- Direct development on `main`; no feature branches.
- Keep tests in `parser/parser_test.go`; no new test files.
- Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` incrementally.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continuing development, but must be diagnosed and fixed.

## Acceptance
- A public `ParseSource` call parses the cross-nested ASCII/BOS composite without error.
- AST preserves the procedure/dictionary/array/BOS array hierarchy and all sibling order.
- BOS numeric value and exact source span are verified.
- ASCII siblings immediately after BOS payloads at multiple nesting levels are retained with expected values and offsets.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceASCIIBOSCrossNestedCompositesPreserveOrder` to `parser/parser_test.go`.
- [x] Covered an ASCII outer array containing a procedure and dictionary, with an ASCII value array containing a BOS IEEE-754 real array and following ASCII integer.
- [x] Asserted composite hierarchy, source order, exact BOS wrapper offsets, decoded 1.5 value, and inner/procedure/outer ASCII siblings.
- Source test commit: `06166a187774d1fe69d30f204e7d0a25cf029e37`; hosted CI validation pending.


## Validation closure
- [x] CI #3635 (run `50617715507`, final source SHA `06166a187774d1fe69d30f204e7d0a25cf029e37`) passed gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet.
- [x] Closed Increment 1443.
