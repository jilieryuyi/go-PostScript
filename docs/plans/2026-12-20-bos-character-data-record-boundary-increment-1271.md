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
- [ ] Parse only complete 8-byte records before the earliest character-data offset; allow the trailing bytes between the last complete record and an in-range unaligned character-data start.
- [ ] Preserve deterministic rejection for out-of-range character-data offsets and record/data overlap.
- [ ] Normalize array-reference-to-character-data rejection to the existing Lexer boundary error contract.
- [ ] Keep BOS regressions in existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] Run gofmt, focused BOS tests, full suite, Race, Lexer/Parser coverage, Fuzz, and Vet through CI; record exact results.
- [ ] Update plan/status/archive with completion state and CI evidence.

## Validation
- Static source audit only; no local Go test execution.
- CI #3410: Go test failed in Lexer/Object/Parser/VM; Race failed because the same package tests fail; Lexer and Parser fuzz jobs passed; Vet passed; Lexer coverage was 749/750 statements, Parser 100%.
- CI #3415: pending/queued; no pass is claimed.
