# Increment 1387 — CI formatting and Lexer coverage remediation

Date: 2026-12-20
Branch: `main`
Scope: Repair the concrete failures reported by Go CI run #3541 without weakening the 100% Lexer/Parser coverage gate.

## Findings from run #3541

Source revision: `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.

- `gofmt` failed only for `lexer/lexer_test.go`, due to one extra blank line before `TestASCII85DecodedCapacityBoundaries`.
- Baseline `go test ./...` was skipped because formatting failed.
- Parser statement coverage was 704/704 (100.0%).
- Lexer statement coverage was 765/767 (99.7%).
- The missing Lexer coverage was traced to the capacity-rejection path in `decodeASCII85Token` and a redundant `ordinary > maxInt-8` branch in `ascii85DecodedCapacity`.
- Race detector, Lexer fuzz, Parser source fuzz, Parser token-stream fuzz, and `go vet` all completed successfully.

## Plan

| Item | Work | Status |
|---|---|---|
| 1387.1 | Remove the gofmt violation in the existing Lexer test file | [ ] Pending |
| 1387.2 | Refactor the checked ASCII85 capacity calculation so its overflow failure path can be directly tested without allocating an enormous input | [ ] Pending |
| 1387.3 | Remove the mathematically unreachable ordinary-expansion guard while preserving overflow-safe arithmetic | [ ] Pending |
| 1387.4 | Add focused boundary tests to `lexer/lexer_test.go`; keep module tests consolidated | [ ] Pending |
| 1387.5 | Run gofmt, Lexer tests, Parser tests, full `go test ./...`, race, coverage, fuzz and vet | [ ] Pending |
| 1387.6 | Confirm new GitHub CI is green and archive exact run result | [ ] Pending |

## Implementation constraints

- Preserve the 100% statement-coverage gate; do not lower thresholds or exclude files.
- Keep all ASCII85 tests in `lexer/lexer_test.go`.
- Test the capacity error path using synthetic integer bounds through a small helper, not unsafe slice headers or huge allocations.
- Preserve the `MaxInt` overflow safety of the ordinary and zero-shorthand expansion calculation.
- No unrelated parser or Lexer changes.

## CI reference

- Failed run #3541: https://github.com/jilieryuyi/go-PostScript/actions/runs/50596740286
- Its terminal job result: race and all three fuzz steps plus vet passed; formatting and Lexer coverage gate failed; baseline tests were skipped.
