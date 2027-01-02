# Increment 1391 — Enforce BOS count/header consistency in the decoder

Date: 2026-12-20
Branch: `main`
Scope: make the low-level BOS object-sequence decoder enforce the same count-width invariant as the source header and Parser metadata validator.

## Findings
- Increment 1390 added `HeaderSize` and Parser-side limits (4-byte header: 255; 8-byte header: 65535).
- The private `decodeBinaryObjectSequence` helper independently derives header width from `totalSize-len(payload)`, but did not enforce either count limit.
- The normal scanner currently supplies bounded counts, so ordinary source decoding is protected; direct internal callers/tests could nevertheless construct contradictory decoder arguments and receive metadata that Parser would later reject.

## Incremental checklist
- [x] 1391.1 Trace scanner-to-decoder metadata flow and confirm the missing low-level invariant.
- [x] 1391.2 Reject counts above 255 for a 4-byte header and above 65535 for an 8-byte header inside `decodeBinaryObjectSequence`.
- [x] 1391.3 Add regression cases to existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] 1391.4 Run targeted Lexer/Parser tests and the full suite; inspect CI for source SHA `8f25d3cb33057804f2cb1e70fbf0b08ea5e7f4dc`. CI #3562 (run `50600884656`) is pending; no test result yet.
- [ ] 1391.5 Reconcile any CI failures and update the plan/status/log with verified results.

## Compatibility and safety
- No valid scanner-produced stream changes behavior: on-disk header fields already cap these values.
- Direct decoder calls with impossible count/header combinations now fail early with explicit diagnostics.
- Test files remain grouped by module.
- Main branch only; do not claim tests pass before an actual run.

## Implementation notes
- The decoder validates header width first, then applies the width-specific count ceiling before object-record bounds checks.
- Regression coverage uses empty payloads intentionally: the count-width invariant must reject malformed metadata before the later record-capacity check.
