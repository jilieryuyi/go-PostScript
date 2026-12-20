# Increment 1389 — Parser BOS extended-header integration boundary

Date: 2026-12-20
Branch: `main`
Scope: verify a valid eight-byte BOS extended header whose top-level object count is within the normal one-byte range.

## Goals
- Preserve the Lexer contract that an initial zero count byte selects the extended header, even when the decoded 16-bit count is 1..255.
- Exercise the complete source bytes -> Lexer -> Parser path.
- Keep regression coverage in `parser/parser_test.go`; no new test file.

## Incremental checklist
- [x] 1389.1 Inspect BOS normal/extended header decoding and boundary tests across all four BOS encodings.
- [x] 1389.2 Confirm Lexer explicitly accepts extended-header top-level counts 1, 255, 256, and 65535.
- [x] 1389.3 Identify missing Parser end-to-end coverage for an extended header with a small top-level count.
- [ ] 1389.4 Add and validate the regression test in the existing Parser test file.
- [ ] 1389.5 CI #3555 (`50600160206`) was cancelled by the subsequent source push for Increment 1390 before its steps executed. The regression test remains unverified until the later CI candidate completes.

## Contract finding
- The first header count byte being zero selects the eight-byte extended form. The 16-bit count field may be less than or equal to 255; do not infer header form from the decoded count alone.
- Parser envelope validation uses a conservative minimum-size check and does not currently reject such valid envelopes. The gap is explicit integration coverage, not a demonstrated production-code defect.

## Guardrails
- Main branch only.
- Preserve the concentrated Parser test layout.
- Do not claim CI success before the final source SHA completes required checks.

## CI status
- The previous run #3554 for Increment 1388 was cancelled by the new source push due to the workflow's `cancel-in-progress: true` concurrency policy. It did not execute validation steps.
- The new source SHA is covered by CI #3555 (run `50600160206`), currently queued.

## Superseding validation note
- Increment 1390 extends the same BOS regression path with explicit header-width metadata and tests. Its CI candidate #3560 (`50600426410`) targets source SHA `047b7c98a2c7c34c0874964eb58976bacaeebfa4` and is pending; no test result is available yet.
