# Increment 1442 — Interleaved BOS IEEE-754 composites in one public source array

Date: 2026-12-20
Branch: `main`

## Goal
Verify that independently encoded BOS IEEE-754 real arrays with mixed byte-order variants can be interleaved in one enclosing PostScript array, preserving AST order, decoded float bits, each BOS source span, and parsing of the following ASCII sibling.

## Planned work
- [x] Confirm Increment 1441 CI #3633 (run `50617032921`) passed all required checks on final source SHA `501c73ecd9ee7c6290068b45b70b329941ce53e4`.
- [x] Inspect existing BOS source/object helpers and nested IEEE-754 AST assertions; reuse `bosParserSource` and `bosParserObject`.
- [x] Archive this plan before source changes.
- [x] Add one grouped test to `parser/parser_test.go` constructing four adjacent one-real BOS envelopes (variants 128, 129, 130, 131) inside a single nested PostScript array, with distinct finite IEEE-754 bit patterns and an ASCII integer following the last payload.
- [x] Assert all four BOS envelopes remain ordered array children, each decoded float matches its exact float64 representation and sign bit, and each wrapper's start/end offsets match its byte range.
- [x] Assert the following ASCII integer remains the final sibling and occupies its exact one-byte source span.
- [x] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [x] Confirm all CI gates passed on the final source revision; no CI corrections were required.

## Constraints
- Work directly on `main`; do not create feature branches.
- Keep related parser tests in `parser/parser_test.go`; do not add a new test file.
- Incrementally update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- Do not claim local test execution; hosted CI is the validation source.
- CI failures do not block continued development but must be diagnosed and corrected.

## Acceptance
- Four distinct BOS envelopes with byte-order variants 128–131 appear in the expected source and AST order inside one enclosing array.
- Distinct values include positive one, negative zero, smallest positive subnormal, and negative one.
- Exact decoded float bits/sign and per-envelope byte spans are asserted.
- The trailing ASCII integer value 7 remains after the final BOS payload with exact source span.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceInterleavedBOSIEEE754VariantsPreserveCompositeOrder` to `parser/parser_test.go`.
- [x] Constructed four distinct adjacent BOS envelopes (128–131) inside one nested array, with positive one, negative zero, smallest positive subnormal, and negative one payloads.
- [x] Asserted wrapper ordering, exact per-envelope source spans, float64 bit identity/sign, and the trailing ASCII integer's value and byte span.
- Source test commit: `222052668fcc800c28b9ccfcbf30aea32518655b`; hosted CI validation pending.


## Validation closure
- [x] CI #3634 (run `50617388994`, final source SHA `222052668fcc800c28b9ccfcbf30aea32518655b`) passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and coverage gate, Race, all three configured Fuzz targets, and Vet.
- [x] Closed Increment 1442.
