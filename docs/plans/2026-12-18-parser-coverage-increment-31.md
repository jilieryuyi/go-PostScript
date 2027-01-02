# ASCII85 arbitrary-payload round-trip fuzz increment 31 — 2026-12-18

> Branch: `main`
> Scope: successful ASCII85 decode paths with arbitrary binary payloads and PostScript whitespace.
> Test organization: extend existing `lexer/lexer_test.go`; no new test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L31-01 | Audit ASCII85 scanner and existing edge tests | Completed (static) | Scanner strips all PostScript whitespace and requires complete encoded consumption |
| L31-02 | Add arbitrary binary payload seeds | Completed (code added) | Empty, short, zero, high-byte, delimiter-like and whitespace payloads |
| L31-03 | Add ASCII85 encode/decode round-trip fuzz target | Completed (code added) | Encode arbitrary payload, inject PostScript whitespace, decode via Lexer and compare exact bytes |
| L31-04 | Assert token source span and EOF boundary | Completed (code added) | Token text equals complete source and EOF is at exact source end |
| L31-05 | Keep Lexer tests consolidated | Completed | Existing `lexer/lexer_test.go` only |
| L31-06 | Execute Lexer tests/fuzz and generate coverprofile | Pending | Requires actual Go execution |
| L31-07 | Archive plan and update rolling records | Completed | Increment recorded |

## Change

Added `FuzzASCII85RoundTripWithPostScriptWhitespace`. It accepts arbitrary payload bytes, encodes them with Go's ASCII85 encoder, intersperses PostScript whitespace bytes (space, tab, LF, CR, FF, VT), and asks the Lexer to decode the wrapped `<~...~>` string. The oracle checks exact payload bytes, token kind, source text, and EOF offsets.

The fuzz input is bounded to 4096 bytes per case. No production code or additional test file was added.

## Verification boundary

Fuzz target code is committed, but no Go execution is implied. Lexer / Parser tests, fuzz campaigns, Race, Vet, and coverprofiles remain pending. The 100% Lexer / Parser statement-coverage target remains unmeasured and unaccepted.

### Increment 31 runner check

- Go CI #1416 (Run `50253480490`) and Runner Diagnostic #809 (Run `50253480294`) both failed with `steps=null` and `logs_url=null`.
- No Go checkout, setup, unit test, fuzz, or coverage command is evidenced. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. L31-06 remains pending.
