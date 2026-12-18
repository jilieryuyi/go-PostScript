# PostScript name escape decoder fuzz increment 29 — 2026-12-18

> Branch: `main`
> Scope: direct fuzzing of `decodeName` against an independent implementation of the PostScript `#xx` escape grammar.
> Test organization: extend existing `lexer/lexer_test.go`; no new test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L29-01 | Inspect name scanner and escape decoder contract | Completed (static) | `#` must be followed by exactly two hexadecimal digits; other bytes pass through |
| L29-02 | Add valid and malformed fixed seeds | Completed (code added) | Include empty/plain names, escaped delimiters, NUL/high bytes, truncated and invalid escapes |
| L29-03 | Add direct decoder fuzz target with independent reference oracle | Completed (code added) | Compare successful decoded bytes; malformed escapes must return errors |
| L29-04 | Keep Lexer tests consolidated | Completed | Fuzz target is in `lexer/lexer_test.go` |
| L29-05 | Execute Lexer tests and fuzz campaign; generate coverprofile | Pending | Requires actual Go execution |
| L29-06 | Archive plan and update rolling records | Completed | Increment recorded |

## Change

Added `FuzzDecodeNameEscapesMatchesReference` to the existing Lexer test file. The target directly exercises `decodeName` using arbitrary byte sequences. A compact independent reference implementation applies the PostScript name escape grammar: ordinary bytes are copied, while `#xx` consumes two hexadecimal digits and emits one decoded byte. Truncated or non-hex escapes must be rejected.

The seed corpus covers plain and empty names, escaped slash/hash, NUL and high-byte escapes, and malformed/truncated escape sequences. No production code or additional test file was added.

## Verification boundary

The fuzz target and seeds are committed, but no Go execution is implied. Lexer / Parser tests, fuzz campaigns, Race, Vet, and coverprofiles remain pending. The 100% Lexer / Parser statement-coverage target remains unmeasured and unaccepted.

### Increment 29 runner check

- Go CI #1414 (Run `50253005272`) and Runner Diagnostic #789 (Run `50253005280`) both failed with `steps=null` and `logs_url=null`.
- No Go checkout, setup, unit test, fuzz, or coverage command is evidenced. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. L29-05 remains pending.
