# Increment 194 — BOS extended-header CRLF split-boundary recovery

## Goal

Verify that an extended BOS header read in two stages preserves CRLF line accounting when CR is the final byte of the initial three-byte prefix and LF is the first byte of the four-byte extended length field.

## Scope

- Add a table-driven regression test to the existing `lexer/lexer_test.go` BOS recovery group.
- Cover BOS token types 128–131 (big/little endian and native-real variants).
- Use a malformed extended length that exceeds available input in both byte orders, ensuring failure occurs only after the complete 4-byte extended header has been consumed.
- Append a normal Name after the header and assert its exact byte offset, line, and column; assert repeated EOF is stable.
- Verify the LexError remains anchored at the BOS introducer and its message identifies the extended length/input bound.
- No new test file; no production change unless the test exposes a defect.

## Checklist

- [x] Add focused test to `lexer/lexer_test.go`.
- [ ] Run gofmt and focused BOS test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or unavailable environment.
- [x] Append results to development plan, status, and log.
- [ ] Record CI evidence separately; infrastructure failures do not block development.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

For all four BOS variants, CRLF split across the two header reads advances one physical line only, the scanner resumes at the first byte after the complete extended header, and EOF remains deterministic. No test pass is claimed without actual Go command output.
