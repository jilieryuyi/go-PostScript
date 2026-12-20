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
- [x] Updated record scanning to stop at complete 8-byte records before the earliest character-data offset; valid in-range unaligned character-data starts no longer create a fictitious partial record (commit `d305fe0`; follow-up range-error precedence fix `4df5124`).
- [x] Preserved out-of-range rejection (unaligned invalid offsets report boundary alignment) and record/data overlap checks.
- [x] Array references that cross into character-data now use the established object-record/string-data overlap diagnostic.
- [ ] Keep BOS regressions in existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] CI #3416 (run `50570079130`, commit `d305fe0`) is queued and CI #3417 (run `50570141382`, commit `4df5124`) is queued; await focused/full test, Race, coverage, Fuzz, and Vet results. No validation pass is claimed.
- [ ] Update plan/status/archive with completion state and CI evidence.

## Validation
- Static source audit only; no local Go test execution.
- CI #3410: Go test failed in Lexer/Object/Parser/VM; Race failed because the same package tests fail; Lexer and Parser fuzz jobs passed; Vet passed; Lexer coverage was 749/750 statements, Parser 100%.
- CI #3415: pending/queued; no pass is claimed.
