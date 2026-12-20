# Increment 1481 — Parser integration matrix for decimal exponent forms

Status: PLANNED

## Goal
Verify that the public Parser preserves the full decimal-exponent grammar matrix produced by the Lexer, including token kind, spelling, value bits, literal execution attribute, order, and source spans.

## Existing evidence and gap
- Increment 1480 added a Lexer-level matrix for 216 valid exponent forms and 23 malformed candidates.
- Existing Parser tests cover representative exponent forms and numeric lookalikes, but do not carry the entire cross-product through public ParseSource in one nested composite.
- This increment tests propagation and AST construction; it does not duplicate Lexer grammar assertions or change production code.

## Implementation
- [x] Add one table-driven integration test to existing parser/parser_test.go.
- [x] Build one array source containing all 216 valid forms and 23 malformed numeric-like names.
- [x] For each valid form, assert AtomNode, Real token, exact Text, non-executable array-literal attribute, and float64 value bits equal to the corresponding standalone Lexer token.
- [x] For each malformed form, assert AtomNode, Name token, exact Text/Value, and executable-name attribute.
- [x] Assert AST child count/order and exact byte offsets/line/column spans for every child.
- [x] Keep Parser tests grouped in parser/parser_test.go; no new test file and no production changes unless a real integration defect is demonstrated.

### Implementation result
- Added `TestParseSourceRealExponentGrammarMatrix` to parser/parser_test.go.
- Public ParseSource receives one array containing 216 valid exponent spellings and 23 malformed numeric-like names.
- Verified every AST node against the standalone Lexer token, including kind, value, exact spelling, executable attribute, ordering, and byte/line/column spans.
- No production changes or new test files.

## Validation
- [x] gofmt and go test ./... passed.
- [x] Lexer and Parser statement coverage gates remained 100%.
- [x] Race Detector, all three configured Fuzz targets, and go vet passed.
- [x] CI #3721 (run 50656819990) passed all 20 workflow steps on source SHA `43ea77b0bd7de09ed99367834a5937a2be502c79`.
- [x] Increment 1481 complete.

## Constraints
- Work directly on main.
- Preserve Lexer semantics; this is an integration-only regression.
- Do not claim 100% language conformance from statement coverage.


### CI correction record
- CI #3718 failed at gofmt before full tests; no test failure was reported because the test step was skipped.
- Corrected formatting, restored the preceding test's doc comment association, and made the malformed-name executable attribute explicit.
- Final validation must target the latest source SHA, not the earlier failed/cancelled runs.
