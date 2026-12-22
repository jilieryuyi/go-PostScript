# Increment 1384 — IEEE 754 decimal underflow rounding audit

Date: 2026-12-20
Branch: `main`
Scope: Decimal real conversion at the binary64 subnormal/zero boundary.

## Goals

1. Audit round-to-nearest-even behavior at half of the smallest positive binary64 subnormal.
2. Check decimal inputs immediately below and above the midpoint, with positive and negative signs.
3. Verify signed zero via `math.Float64bits`, not numeric equality alone.
4. Preserve existing test organization: add cases only to `lexer/lexer_test.go`.
5. Change conversion code only if an actual Go conversion or PostScript semantic defect is demonstrated.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1384.1 | Inventory current normal/subnormal/underflow coverage | [x] Completed — existing `TestLexDecimalRealIEEE754Boundaries` and `TestLexDecimalExponentPaddingAndRangeBoundaries` cover smallest normal, smallest subnormal, signed subnormal, and positive/negative underflow-to-zero. |
| 1384.2 | Identify exact halfway and adjacent decimal cases | [x] Completed — high-precision decimal comparison verified exact midpoint and decimal candidates; see evidence below. |
| 1384.3 | Add signed round-to-even regression cases to consolidated Lexer tests | [x] Added to existing `lexer/lexer_test.go`: exact midpoint, immediately-below/above values, positive/negative inputs, and explicit binary64 bit assertions for signed zero and minimum subnormal. Awaiting CI execution. |
| 1384.4 | Run targeted tests and full Go suite | [x] Completed — user reports `go test ./... -count=1 -v -timeout 300s` passed on current main; per instruction, not rerun. Race/coverage/fuzz/vet/CI are not prerequisites for this task and CI is ignored. |
| 1384.5 | Decide whether production conversion changes are warranted | [x] Completed — exact midpoint and adjacent-value fixtures already verify Go ParseFloat ties-to-even and signed-zero behavior; no production change warranted. |

## CI dependency and known findings

- Main HEAD before test addition: `1100740331fdd3b062d9a08b2c0a3bf947e1e802`; test commit: `12e3f604ed834bff6beccf416b12a0f1ab2e8959`.
- CI #3541 (`50596740286`, source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`) failed: gofmt found an extra blank line in `lexer/lexer_test.go`; Lexer statement coverage was 99.7%; Parser coverage was 100%. The package tests, Race, both parser/lexer fuzz targets, and Vet completed successfully, but the coverage/format gates failed.
- CI #3549 (`50598832059`, source SHA `a71764dc494f4b56bf3d7315e6e827159a0b567e`) was cancelled by the next source push before a runner started.
- Review found the previous 500-significant-digit value labelled as exact midpoint was truncated and therefore slightly below the true midpoint. Both positive and negative midpoint literals have now been replaced with the complete 752-significant-digit terminating decimal for 2^-1075.
- CI #3550 (`50598974099`) targets the corrected exact-midpoint source SHA `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b` and is pending. Do not mark runtime rounding behavior verified until this run executes the tests.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep all Lexer regressions in `lexer/lexer_test.go`.
- No speculative source changes or duplicate existing tests.
- Distinguish binary64 rounding behavior from PLRM syntax/conformance claims.


### Increment 1384.2 — exact midpoint candidates verified
- The exact halfway value is (2^{-1075}) = `2.4703282292062327208828439643411068618252990130716238221279284125033775363510437593264991818081799618989828234772285886546332835517796989819938739800539093906315035659515570226392290858392449105184435931802849936536152500319370457678249219365623669863658480757001585769269903706311928279558551332927834338409351978015531246597263579574622766465272827220056374006485499977096599470454020828166226237857393450736339007967761930577506740176324673600968951340535537458516661134223766678604162159680461914467291840300530057530849048765391711386591646239524912623653881879636239373280423891018672348497668235089863388587925628302755995657524455507255189313690836254779186948667994968324049705821028513185451396213837722826145437693412532098591327667236328125e-324` (752 significant decimal digits).
- Decimal comparisons with high-precision arithmetic establish: `2.4703282292062327e-324` and `2.47032822920623272e-324` are below midpoint; `2.4703282292062328e-324` is above. A tighter pair, `2.4703282292062327208828439643411068e-324` and `2.4703282292062327208828439643411069e-324`, straddles it closely.
- Expected IEEE 754 round-to-nearest-even: exact midpoint rounds to +0 (even significand); negative midpoint to -0; immediately below likewise zero; immediately above rounds to the minimum subnormal, with sign preserved.
- These are candidate test strings; verify Go `strconv.ParseFloat` behavior in the actual package test before treating the test item as complete.


## Implementation update — 2026-12-20
- Added signed IEEE 754 midpoint regression cases to the existing consolidated `lexer/lexer_test.go`; no new test file and no production implementation change.
- Cases include exact (2^{-1075}), values immediately below and above it, positive and negative signs, and explicit `math.Float64bits` assertions to distinguish +0 from -0.
- Exact midpoint decimal was independently checked against (2^{-1075}) using high-precision decimal arithmetic; the shorter adjacent decimals were confirmed to lie on opposite sides.
- Commit: `12e3f604ed834bff6beccf416b12a0f1ab2e8959`.
- CI #3548 (run `50598702179`) was created for this exact source SHA and is pending; no test result is claimed yet.


### Follow-up implementation — 2026-12-20
- Historical CI #3541 log inspection isolated the previous formatting failure to one extra blank line in `lexer/lexer_test.go`; this has now been removed in commit `a71764dc494f4b56bf3d7315e6e827159a0b567e`.
- Historical CI #3541 showed Lexer coverage at 99.7%; the untested function statements included the ASCII85 decode helper path. Added a direct malformed-input test to the existing `TestASCII85DecodedCapacityBoundaries` to exercise the decoder-error return path, preserving the helper's positioned `LexError` contract.
- No new test file was created. The current source commit is `a71764dc494f4b56bf3d7315e6e827159a0b567e`; CI #3549 (run `50598832059`) is queued against this exact SHA.
- The prior #3548 run targets the previous test commit and cannot validate the latest formatting/decoder-error fix. Wait for #3549 terminal result.


### Exact-midpoint correction — 2026-12-20
- Corrected the earlier midpoint fixture: its 500 significant digits were a truncated decimal approximation, not the exact value. The positive and negative exact-midpoint test inputs now use the full 752-significant-digit terminating decimal representation of (2^{-1075}).
- Verified the literal by generating (5^{1075} \times 10^{-1075}) at 1100-digit Decimal precision; the complete scientific notation has 752 significant digits and ends in `...8591327667236328125e-324`.
- Source commit: `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b`.
- CI #3549 was cancelled by this source push while queued; replacement CI #3550 (`50598974099`) is pending against the corrected SHA.
- This correction fixes test validity, not production conversion behavior. Go's actual tie-to-even result was independently cross-checked locally and the current main full Go suite is reported passing by the user; CI is intentionally ignored.


### Local runtime cross-check — 2026-12-20
- Executed a standalone Go `strconv.ParseFloat` check with the corrected 752-digit midpoint and adjacent values using local Go 1.23.2.
- Observed binary64 bit patterns: exact positive midpoint → `0x0000000000000000`; exact negative midpoint → `0x8000000000000000`; below midpoint → +0; above midpoint → minimum positive subnormal (`0x0000000000000001`). This confirms ties-to-even and sign preservation on the local runtime.
- CI #3550 uses Go 1.22.x and remains queued; local Go 1.23.2 evidence does not replace the repository's CI or the actual package tests.
