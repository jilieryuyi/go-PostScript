# Increment 1484 — Parser overflow diagnostics inside composite objects

Status: PLANNED

## Goal
Verify that numeric exponent overflow inside arrays, procedures, dictionaries, and nested composites propagates the original positioned Lexer error through public ParseSource without returning a partial Program.

## Existing evidence and gap
- Parser tests already cover decimal exponent overflow at the root and after a valid root with CRLF comments.
- Increment 1483 verifies Lexer.All() atomicity and Next()/All() error parity.
- Dedicated public ParseSource cases for overflow located inside each composite context and a nested composite were not found.

## Implementation
- [x] Add one table-driven regression to existing parser/parser_test.go.
- [x] Cover overflow inside an array, procedure, dictionary value, and nested composite.
- [x] Include positive, negative, and exponent-parser-range overflow spellings.
- [x] Assert ParseSource returns a nil Program and the original *lexer.LexError.
- [x] Compare ParseSource diagnostics with Lexer.All() for exact message and Position.
- [x] Independently compute expected byte offset, line, and column (including CRLF) for the overflow token.
- [x] Keep Parser tests in parser/parser_test.go; no new test file and no production changes unless a real defect is demonstrated.

### Implementation result
- Added `TestParseDecimalExponentOverflowInsideCompositeObjectsPreservesDiagnostics` to parser/parser_test.go.
- Covered overflow in an array element, procedure operand, dictionary value, and nested composite dictionary value.
- Verified ParseSource returns nil Program and the same positioned `*lexer.LexError` as Lexer.All(), including exact CRLF-aware byte/line/column location.
- No production changes or new test files.

## Validation
- [x] gofmt and go test ./...
- [x] Lexer and Parser statement coverage gates remain 100%.
- [x] Race Detector, all configured Fuzz targets, and go vet pass.
- [x] Inspect hosted CI for exact source SHA.
- [x] Mark complete only after all workflow steps succeed.

## Constraints
- Work directly on main.
- Preserve lexical diagnostic identity and parser no-partial-program behavior.
- Keep same-module tests consolidated.


## Completion
- CI #3727 (run `50658404325`) passed every workflow step on source SHA `60ac637c14f41b56029738e602470615b9bbd3aa`: gofmt, full tests, both 100% coverage gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- Increment 1484 is complete; tests remain in `parser/parser_test.go`, with no new test file or production change.
