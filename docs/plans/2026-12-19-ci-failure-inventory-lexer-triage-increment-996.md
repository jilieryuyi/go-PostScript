# Increment 996 — CI failure inventory and Lexer conformance triage

Date: 2026-12-19
Branch: `main`

## Objective
Re-establish a reliable baseline after several code/test increments could not obtain hosted runners. Avoid treating an old failing run as proof that the current tree still fails in the same way.

## Evidence reviewed

- Go CI #3046, run `50505599792`, commit `a8831c708f6d56fbe11136434dd4bbc91a7eaf01`, completed with failures.
- The #3046 job log contains failures across Lexer token classification, mixed ASCII/binary input, BOS validation and truncation handling, numeric-array decoding, UTF-8 positions/recovery, and VM dictionary/execution-stack semantics.
- The same historical log reports ASCII85 rejection failures for `<~uuuuu~>` and `<~zz~>`. Those observations predate the strict validator commit `86095c56bf138093042031482270ccb64ba499aa` and the valid repeated-zero fixture correction `3aa8b4999ab2a9b1735711aeb5e2c636a05ebbfe`; they must be re-evaluated on current main.
- PLRM system-name constants contain 226 entries for indices 0–225 and 225 entries for 256–480. The 226–255 gap is intentionally unassigned. Existing test anchors (including 0, 48, 49, 225, 256, 368, 376, 427–430, and 480) match the source constants.
- Current Go CI #3052 (run `50506878284`, commit `3aa8b4999ab2a9b1735711aeb5e2c636a05ebbfe`) remains pending and has no allocated jobs. Runner Diagnostic #2666 is queued.

## Decisions

1. Do not use #3046 to claim the latest code still fails the same tests.
2. First obtain a fresh run for current main. If runners remain unavailable, continue code review and maintain a clearly marked pending validation list.
3. For each failure, inspect the exact assertion and implementation, establish the relevant PostScript/PLRM rule, and then decide whether implementation or test fixture is wrong.
4. Keep lexer regressions in `lexer/lexer_test.go`, parser regressions in `parser/parser_test.go`, and VM regressions in their existing VM module test file(s); do not proliferate files for the same module.
5. Prioritize Lexer/BOS conformance baseline, then Parser coverage, then the broader VM failure inventory. CI failures do not block development, but they remain visible and must be addressed.

## Checklist

- [x] Inspect complete available #3046 logs.
- [x] Group historical failures by subsystem.
- [x] Verify PLRM system-name table cardinality and sampled anchors.
- [ ] Obtain current-main CI result.
- [ ] Reproduce current Lexer/BOS failures and classify against specification.
- [ ] Resume Parser and VM work after the current baseline is established.

## Code and test changes

None. This increment records diagnostic evidence and re-baselines the plan; it does not claim any test passed.
