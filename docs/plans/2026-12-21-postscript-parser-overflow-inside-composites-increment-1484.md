# Increment 1484 — Parser overflow diagnostics inside composite objects

Status: PLANNED

## Goal
Verify that numeric exponent overflow inside arrays, procedures, dictionaries, and nested composites propagates the original positioned Lexer error through public ParseSource without returning a partial Program.

## Existing evidence and gap
- Parser tests already cover decimal exponent overflow at the root and after a valid root with CRLF comments.
- Increment 1483 verifies Lexer.All() atomicity and Next()/All() error parity.
- Dedicated public ParseSource cases for overflow located inside each composite context and a nested composite were not found.

## Implementation
- [ ] Add one table-driven regression to existing parser/parser_test.go.
- [ ] Cover overflow inside an array, procedure, dictionary value, and nested composite.
- [ ] Include positive, negative, and exponent-parser-range overflow spellings.
- [ ] Assert ParseSource returns a nil Program and the original *lexer.LexError.
- [ ] Compare ParseSource diagnostics with Lexer.All() for exact message and Position.
- [ ] Independently compute expected byte offset, line, and column (including CRLF) for the overflow token.
- [ ] Keep Parser tests in parser/parser_test.go; no new test file and no production changes unless a real defect is demonstrated.

## Validation
- [ ] gofmt and go test ./...
- [ ] Lexer and Parser statement coverage gates remain 100%.
- [ ] Race Detector, all configured Fuzz targets, and go vet pass.
- [ ] Inspect hosted CI for exact source SHA.
- [ ] Mark complete only after all workflow steps succeed.

## Constraints
- Work directly on main.
- Preserve lexical diagnostic identity and parser no-partial-program behavior.
- Keep same-module tests consolidated.
