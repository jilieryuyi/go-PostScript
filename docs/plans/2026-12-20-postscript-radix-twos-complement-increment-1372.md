# Increment 1372 — PostScript radix integer two's-complement boundaries

Date: 2026-12-20
Branch: `main`
Base commit: `4049b63041bab89f73ad9a2a216b508e2144ca29`

## Goal

Pin down the PLRM third-edition radix-number rule at the signed integer
boundary. A radix number is parsed as an unsigned integer and converted to an
integer object with the same two's-complement binary representation.

## Planned work

| Item | Work | Status |
|---|---|---|
| 1372.1 | Compare current radix conversion and tests with PLRM §3.2 | [x] Complete |
| 1372.2 | Add signed-boundary radix cases to existing lexer range table | [x] Complete |
| 1372.3 | Add direct parseNumber boundary cases to the existing conversion table | [x] Complete |
| 1372.4 | Keep all tests in existing `lexer/lexer_test.go` | [x] Complete |
| 1372.5 | Run full CI: tests, formatting, coverage, Race, Fuzz and Vet | [ ] Pending — #50594430513 cancelled before checkout; combined source validation in #50594714560 queued |

## Expected cases

- `16#7FFFFFFFFFFFFFFF` → `math.MaxInt64`
- `16#8000000000000000` → `math.MinInt64`
- `16#FFFFFFFFFFFFFFFE` → `-2`
- Existing all-ones case remains `-1`.
- Existing first value beyond uint64 remains a numeric-range error.

## Acceptance

The parser must preserve the exact uint64 bit pattern when converting valid
radix values to int64, and reject values wider than the implementation's
64-bit radix representation. No production change is planned unless the new
regressions expose a defect.

## References

Adobe, *PostScript Language Reference*, 3rd ed., §3.2 “Numbers”:
radix values are unsigned and converted to integer objects with the same
two's-complement binary representation; values beyond implementation limits
produce limitcheck.


## Implementation update

Source commit: `db3c28d11b2bf5cb822300392d953aabdb96cbfa`.
The existing lexer boundary table and direct `parseNumber` table now include
radix encodings for MaxInt64, MinInt64, and -2. The all-ones → -1 and
uint64-overflow cases remain covered. No production code or test file layout
change was needed.

CI #50594430513 was cancelled before checkout when the next source push superseded it. The combined source validation in CI #50594714560 completed successfully.


## CI follow-up

The original run #50594430513 was cancelled when the next source revision
was pushed, as configured by the workflow's `cancel-in-progress: true`
concurrency group. Its test steps did not execute; its incomplete coverage
step is not a source failure. The combined source including the radix tests
is being validated by CI #50594714560, which also includes the ASCII85 fix.


## Final validation

CI #50594714560 completed successfully for source commit
`4c765f1db5360958e6ffaef8ceffd45d3c68f146`. All gates passed: normal tests,
gofmt, Lexer and Parser 100.0% statement coverage, Race, all three Fuzz jobs,
and Vet. Increment 1372 is complete.
