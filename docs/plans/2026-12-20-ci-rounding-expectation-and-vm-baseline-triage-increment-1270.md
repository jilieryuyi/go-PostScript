# Increment 1270 — CI rounding expectation correction and VM baseline triage

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3410 run `50568731872` diagnostics were downloaded and inspected.
- `vm/vm_test.go::TestUnaryNumericOperators` expects `round(-2.5) == -3`; this conflicts with PostScript PLRM Third Edition §8.2, where ties return the greater integer, so the correct result is `-2`.
- Current runtime implementation's negative-half behavior is consistent with the specification; do not change production rounding code.
- CI #3410 also reports Lexer BOS validation precedence/boundary failures, Parser BOS graph/source-position failures, Object indirect-cycle fixture failure, and VM control-flow/dictionary/rollback failures. These require individual evidence-driven triage; do not mass-edit expected errors or weaken assertions.
- CI #3414 run `50569632998` is queued at commit `34dc38a10266f2542317375eb360a1548c715e99`; previous immediate follow-up commits caused intermediate runs to be cancelled. This increment's correction will supersede the queued run.

## Tasks
- [x] Archive the incremental plan before source/test edits.
- [x] Corrected the negative-half rounding expectation from -3 to -2 in the existing grouped VM test file (commit `45efa56`).
- [ ] Review other CI #3410 VM failures for test-fixture errors versus runtime defects; make no speculative changes.
- [ ] Keep all VM regressions in `vm/vm_test.go`; do not create per-test files.
- [ ] CI #3415 (run `50569844522`, commit `45efa56`) is pending/queued; inspect actual test, Race, coverage, fuzz, and vet outcomes when available.
- [ ] Update development plan/status and this archive with commit and CI results.

## Validation
- Static spec audit only; no local Go execution.
- CI #3410: gofmt passed; tests and Race failed; Lexer/Parser fuzz and vet passed; Lexer statement coverage was one branch short of 100%; Parser coverage passed.
- The CI #3414 run is queued; no pass is claimed.
