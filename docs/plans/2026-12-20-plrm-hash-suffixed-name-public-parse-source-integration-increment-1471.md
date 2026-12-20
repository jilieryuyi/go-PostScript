# Increment 1471 — Hash-suffixed names through public ParseSource

Status: IN PROGRESS

## Goal
Verify the lexer's rule that `#` is ordinary PostScript name data through the public Parser API, including executable and literal names nested in composite objects.

## Audit
- Lexer has `TestLexNameHashSuffixesRemainLiteral`, covering `#`, `#0`, `#GG`, `a#`, `a#0`, `a#GG`, and slash-prefixed forms.
- Parser tests cover many literal and executable names, but no dedicated public ParseSource integration matrix for hash-bearing names in nested structures was found.
- Keep tests in parser/parser_test.go; do not add a test file.

## Implementation
- [ ] Add public ParseSource coverage for hash-bearing executable names in an array and procedure.
- [ ] Add literal hash-bearing dictionary keys and executable hash-bearing dictionary values.
- [ ] Include edge forms such as bare hash, invalid hex-looking suffix, and trailing hash; ensure no accidental hex escape decoding.
- [ ] Assert exact token kind, decoded name value, executable flag, original source spelling, and CRLF-aware byte/line/column spans.
- [ ] Keep all tests in parser/parser_test.go; no new test files.

## Validation
- [ ] gofmt check and go test ./....
- [ ] Lexer and Parser statement coverage gates remain at 100%.
- [ ] Race Detector, all configured Fuzz targets, and go vet ./....
- [ ] Diagnostics upload and runner cleanup complete.
- [ ] Record tested source SHA and CI run; only then mark complete.

## Notes
- Development branch: main.
- CI failures must be corrected; canceled runs are not source failures.
- Statement coverage is not equivalent to complete PLRM grammar conformance.
