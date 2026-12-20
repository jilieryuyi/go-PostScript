
### Increment 1374 implementation update
- [x] Added overflow-safe ASCII85 output capacity calculation using division-first arithmetic and MaxInt checks.
- [x] Decoder returns a positioned LexError for an unrepresentable output capacity.
- [x] Added synthetic MaxInt boundary and positioned-error tests in existing `lexer/lexer_test.go`; no new test file.
- [ ] Final source CI validation pending; intermediate run(s) were cancelled by subsequent pushes. See the increment plan for commit SHAs and final validation state.

### Increment 1375 CI reconciliation
- [x] #3529 started a hosted Runner; all executed validation steps succeeded, including tests, gofmt, both 100.0% coverage gates, Race, three Fuzz jobs and Vet.
- [x] Recorded that the overall #3529 workflow conclusion is nevertheless `cancelled`; do not label it a successful workflow run.
- [ ] Increment 1374 source commit `a76429f` awaits #3539; its job remains queued with no Runner steps.
- [ ] PLRM production-by-production audit and real mixed-encoding sample validation remain open.


## Increment 1376 — PLRM ASCII lexical-conventions audit
- [ ] Map each PLRM Third Edition §3.2 lexical production/convention to implementation and existing regression tests.
- [ ] Identify real conformance gaps or stale syntax-matrix claims; do not add redundant code/tests where evidence is already sufficient.
- [ ] Implement any confirmed gap and extend existing `lexer/lexer_test.go` only.
- [ ] Preserve distinction between language conformance and Go statement coverage; validate final source through full CI.
- Plan archive: `docs/plans/2026-12-20-plrm-ascii-lexical-conventions-audit-increment-1376.md`.
- Dependency: wait for Increment 1374 CI #3539 before next source push.


### Increment 1376 audit progress
- [x] Reviewed current ASCII scanner implementation and mapped whitespace/comments, numbers/radix, names/escapes, strings, Hex/ASCII85, delimiters, positions and recovery to existing consolidated tests.
- [x] Reconciled `docs/SYNTAX_SUPPORT.md`; no contradictory conformance claim was found. The outstanding PLRM audit and real mixed-encoding sample items correctly remain open.
- [x] No evidence-backed §3.2 code defect found in this pass; no speculative patch or redundant test was added.
- [ ] Full source CI validation remains gated by Increment 1374 CI #3539.
- Plan: `docs/plans/2026-12-20-plrm-ascii-lexical-conventions-audit-increment-1376.md`.
