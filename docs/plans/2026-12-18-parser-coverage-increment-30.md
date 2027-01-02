# PostScript numeric grammar classification fuzz increment 30 — 2026-12-18

> Branch: `main`
> Scope: numeric spelling classification and conversion consistency.
> Test organization: extend existing `lexer/lexer_test.go`; no new test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L30-01 | Audit numeric grammar and existing boundary tests | Completed (static) | Cover radix, decimal integer, real, and name-lookalike behavior |
| L30-02 | Add fixed fuzz seeds | Completed (code added) | Valid, malformed, overflow, Unicode, and Go-only numeric spellings |
| L30-03 | Add independent numeric grammar oracle | Completed (code added) | Reference parser does not call production grammar helpers |
| L30-04 | Assert parse/conversion consistency | Completed (code added) | No out-of-grammar token is accepted; parsed reals are finite |
| L30-05 | Keep Lexer tests consolidated | Completed | Existing `lexer/lexer_test.go` only |
| L30-06 | Execute Lexer tests/fuzz and generate coverprofile | Pending | Requires actual Go execution |
| L30-07 | Archive plan and update rolling records | Completed | Increment recorded |

## Change

Added `FuzzPostScriptNumericGrammarClassification`. Its independent reference grammar checks radix integers (bases 2–36), signed decimal integers, and PostScript decimal reals. It compares the reference classification with `numericSyntax`, then verifies `parseNumber` never accepts an out-of-grammar token and never returns NaN or infinity. Valid spellings that exceed the implementation's numeric range may correctly fail conversion.

Seeds cover valid forms, malformed exponents and radix digits, invalid bases, Go-only spellings, Unicode digits, embedded NUL, and numeric overflow. No production code or new test file was added.

## Verification boundary

Fuzz target code is committed, but no Go execution is implied. Lexer / Parser tests, fuzz campaigns, Race, Vet, and coverprofiles remain pending. The 100% Lexer / Parser statement-coverage target remains unmeasured and unaccepted.

### Increment 30 runner check

- Go CI #1415 (Run `50253234236`) and Runner Diagnostic #799 (Run `50253234251`) both failed with `steps=null` and `logs_url=null`.
- No Go checkout, setup, unit test, fuzz, or coverage command is evidenced. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. L30-06 remains pending.
