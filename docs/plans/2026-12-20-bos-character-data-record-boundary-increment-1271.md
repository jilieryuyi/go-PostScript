# Increment 1271 — BOS character-data and object-record boundary validation

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3410 log (run `50568731872`) shows a concentrated Lexer failure family across all four BOS encodings.
- `decodeBinaryObjectSequence` currently uses the earliest non-empty string/name byte offset as the loop limit, then rejects a non-8-byte-aligned offset or a final partial record. This incorrectly treats a valid unaligned character-data byte offset (e.g. offset 18 after two 8-byte records) as a partial object record.
- BOS array references into character-data are rejected, but the current message differs from the established boundary contract in Lexer tests.
- A malformed out-of-range unaligned string offset must still fail with a deterministic boundary/range error; do not weaken payload bounds checks.
- CI #3415 (run `50569844522`) remains pending/queued at the time of inspection; it has not validated the prior round-test correction.

## Tasks
- [x] Archive plan before source changes.
- [x] Superseded the earlier unaligned-offset experiment (`d305fe0`, `4df5124`); restored strict 8-byte record alignment in `6611f9a`.
- [x] Restored the established 8-byte record-boundary validation and deterministic unaligned/out-of-range diagnostics (`6611f9a`).
- [x] Classified array references entering/crossing character-data separately from out-of-sequence references; overlap diagnostic retains the legacy array-reference wording (`0e36511`).
- [ ] Keep BOS regressions in existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] CI #3416–#3418 were cancelled by corrective pushes. CI #3420 (run `50570567969`, commit `c75282c`) failed before Go tests: `vm/operator.go` had a malformed `operatorStore` error branch and the BOS change left an unused local `end`. Both compile blockers were corrected in `5f92e44`; CI #3421 (run `50570693999`) is queued. No tests/coverage/fuzz/vet pass is claimed yet.
- [ ] Update plan/status/archive with completion state and CI evidence.

## Validation
- Static source audit only; no local Go test execution.
- CI #3410: Go test failed in Lexer/Object/Parser/VM; Race failed because the same package tests fail; Lexer and Parser fuzz jobs passed; Vet passed; Lexer coverage was 749/750 statements, Parser 100%.
- CI #3415: pending/queued; no pass is claimed.
