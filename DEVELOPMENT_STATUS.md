
### Increment 1374 implementation update
- [x] Checked capacity helper and positioned LexError handling implemented.
- [x] Synthetic overflow boundary and error-position tests added to existing Lexer test module.
- [x] Test organization preserved; no new test file.
- [ ] Full CI for the final source commit pending; do not claim validation until run completion.

### Increment 1375 CI reconciliation
- [x] #3529's executed steps all report success: ordinary tests, formatting, Lexer/Parser 100.0% statement coverage, Race, three Fuzz jobs and Vet.
- [x] Overall #3529 conclusion is `cancelled`, not `success`; status is recorded accurately.
- [ ] Latest ASCII85 overflow source commit `a76429f` awaits CI #3539 (queued, no Runner/steps).
- [ ] Full PostScript grammar conformance and real mixed-encoding samples remain pending.


## Increment 1376 — PLRM ASCII lexical-conventions audit
- [ ] Audit §3.2 whitespace/comments, numbers/radix, names/escapes, strings, delimiters, source positions and EOF recovery against code and tests.
- [ ] Record any genuine gaps and implement only evidence-backed changes.
- [ ] Keep Lexer tests in existing `lexer/lexer_test.go`; no per-feature test files.
- [ ] Full CI required after final source change; language conformance cannot be inferred from 100.0% statement coverage.
- Status: planned; source work is intentionally gated on CI #3539 for Increment 1374.
- Plan: `docs/plans/2026-12-20-plrm-ascii-lexical-conventions-audit-increment-1376.md`.
