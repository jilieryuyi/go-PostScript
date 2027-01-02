# Increment 1373 — ASCII85 zero-shorthand output capacity

Date: 2026-12-20
Branch: `main`
Source commit: `4c765f1db5360958e6ffaef8ceffd45d3c68f146`

## Finding

The ASCII85 validator correctly accepts `z` only at tuple boundaries, and
the standard shorthand expands one input byte to four zero output bytes.
However, `decodeASCII85Token` originally sized its output buffer using only
the ordinary five-character/four-byte expansion ratio. The existing two-`z`
case fit because of the fixed eight-byte allowance; longer runs could exceed
the allocated capacity.

## Planned work and status

| Item | Work | Status |
|---|---|---|
| 1373.1 | Audit accepted ASCII85 shorthand expansion against decoder capacity | [x] Complete |
| 1373.2 | Add three-`z` and ten-`z` regressions in existing Lexer test group | [x] Complete |
| 1373.3 | Include the count of zero-shorthand tuples in output capacity | [x] Complete |
| 1373.4 | Keep regression tests in `lexer/lexer_test.go`; no new test file | [x] Complete |
| 1373.5 | Inspect full CI including radix boundary regressions | [x] Complete — run #50594714560 passed all gates |

## Implementation

- `decodeASCII85Token` now counts `z` bytes and reserves four additional
  destination bytes for each shorthand.
- Existing `zz` coverage remains; new tests cover `zzz` (12 zero bytes) and
  ten `z` bytes (40 zero bytes).
- No parser or unrelated Lexer behavior was changed.

## Validation

CI #50594714560 completed successfully for this source commit. Normal tests,
gofmt, Lexer and Parser 100.0% statement coverage, Race, all three Fuzz jobs,
and Vet all passed.
