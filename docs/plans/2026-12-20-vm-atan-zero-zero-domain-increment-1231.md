# Increment 1231 — PostScript atan zero/zero domain

Date: 2026-12-20
Branch: `main`

## Goal
Make `atan` reject the undefined input pair `0 0`, matching Adobe PostScript Language Reference. Either numerator or denominator may be zero, but not both; `0 0 atan` must report an undefined-result error.

## Tasks
- [ ] Detect both numeric operands equal to zero before computing atan.
- [ ] Preserve both operands when rejecting the undefined pair.
- [ ] Add tests for integer/real zero combinations and valid axis cases in existing `vm/vm_test.go`.
- [ ] Keep VM tests consolidated; do not add a new test file.
- [ ] Verify gofmt, full tests, exact Lexer/Parser 100.0% statement coverage, race, fuzz targets, and vet through CI.

## CI context
Latest observed Go CI #3335 (run `50556459351`) targets source commit `11af5b7a5d0b8ff0b1a932bcac2fed524672a7ec` and remains pending/queued. No runtime validation is inferred.

## Status
Plan archived before source modification.
