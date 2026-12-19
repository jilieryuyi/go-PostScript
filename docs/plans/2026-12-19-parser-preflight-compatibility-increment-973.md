# Parser preflight compatibility regressions — Increment 973

## Evidence
Runner Diagnostic #2567 ran the complete suite and failed. Lexer and Parser statement coverage both passed the 100% gate, but the full test suite did not. Parser logs identify high-leverage contract mismatches:
- unknown-token message now includes a colon although the established test contract is `unknown token kind N`;
- several synthetic BOS fixtures set a non-zero token Start but leave End at zero, so source-span validation correctly rejects them before the intended depth/materialization assertion;
- malformed streams without EOF are now rejected during preflight, while older composite tests still expect a later unterminated-composite error;
- composite diagnostics render delimiter glyphs, while some older tests still assert enum names.

## Scope
- Work directly on current `main`; fetch latest file SHA before each write.
- Restore the existing unknown-token diagnostic spelling; do not weaken token validation.
- Correct the targeted synthetic BOS fixture span so the test reaches depth accounting.
- Align the malformed-EOF and composite-diagnostic assertions with the documented preflight/diagnostic contract, preserving source positions and failure atomicity.
- Keep all Parser tests in `parser/parser_test.go`; no new test file.
- Record full-suite, coverage, and race status separately.

## Checklist
- [x] Restore `unknown token kind N` message.
- [x] Give the synthetic BOS token a valid zero-width or non-zero-width span consistent with its source fixture.
- [x] Reconcile missing-EOF and explicit-EOF composite assertions with preflight ordering.
- [x] Reconcile delimiter diagnostic assertions with actual public formatting.
- [ ] Update status, log, and development plan.
- [ ] Validate with fresh CI; do not claim tests pass until the complete test step succeeds.

## Acceptance
Focused Parser regressions no longer fail due to stale message/span expectations. Validation remains strict; invalid spans are not silently accepted. Full suite and coverage evidence are reported independently.


## Implementation record

- Commit `b0792eb6e4038627546086af17f0d5e780161857`: restored the established `unknown token kind N` diagnostic spelling.
- Commit `e8c27f096df74050115968d982bb12634e273fdd`: corrected synthetic BOS and malformed-payload test spans, updated explicit/missing EOF expectations, and aligned delimiter diagnostics with the current glyph-based messages.
- Parser tests remain in the existing `parser/parser_test.go`; no new test file was created.

## Verification

- [ ] Fresh full-suite, race, fuzz, and formatting validation pending. Runner Diagnostic #2571 is queued for the test-fixture commit. Earlier Runner Diagnostic #2567 showed 100% Lexer/Parser statement coverage but failed the full suite; the failure set included broad Lexer and Parser regressions.
