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
| 1387.1 | Remove the gofmt violation in the existing Lexer test file | [x] Completed — removed the extra blank line before `TestASCII85DecodedCapacityBoundaries`. |
| 1387.2 | Refactor the checked ASCII85 capacity calculation so its overflow failure path can be directly tested without allocating an enormous input | [x] Completed — added `decodeASCII85TokenWithCapacity` and moved the capacity guard into this directly testable path. |
| 1387.3 | Remove the mathematically unreachable ordinary-expansion guard while preserving overflow-safe arithmetic | [x] Completed — the quotient/remainder expansion is bounded by floor(4×MaxInt/5), so the `ordinary > MaxInt-8` branch was redundant; subtraction remains safe. |
| 1387.4 | Add focused boundary tests to `lexer/lexer_test.go`; keep module tests consolidated | [x] Completed — synthetic MaxInt capacity overflow now exercises the error path without large allocation; all ASCII85 tests remain in the existing file. |
| 1387.5 | Run gofmt, Lexer tests, Parser tests, full `go test ./...`, race, coverage, fuzz and vet | [ ] Pending — new source CI run #3543 (ID `50597762032`) is pending. |
| 1387.6 | Confirm new GitHub CI is green and archive exact run result | [ ] Pending — awaiting run #3543. |

## Implementation constraints

- Preserve the 100% statement-coverage gate; do not lower thresholds or exclude files.
- Keep all ASCII85 tests in `lexer/lexer_test.go`.
- Test the capacity error path using synthetic integer bounds through a small helper, not unsafe slice headers or huge allocations.
- Preserve the `MaxInt` overflow safety of the ordinary and zero-shorthand expansion calculation.
- No unrelated parser or Lexer changes.

## CI reference

- Failed run #3541: https://github.com/jilieryuyi/go-PostScript/actions/runs/50596740286
- Its terminal job result: race and all three fuzz steps plus vet passed; formatting and Lexer coverage gate failed; baseline tests were skipped.

## Incremental implementation archive

- Source commit `6771d714d9f5725f22ed5140b648ce07dd1352eb`: factor checked ASCII85 decoding capacity into a testable path and remove the unreachable guard.
- Test commit `1220ac69365a8f04fcf4ab7a7a3812375525c910`: exercise the synthetic capacity-overflow path and fix gofmt spacing in the existing test file.
- CI #3543 is pending for the latest source revision. Do not mark validation complete until the run reaches a terminal result.
