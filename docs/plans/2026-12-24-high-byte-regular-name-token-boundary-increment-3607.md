# Increment 3607 — high-byte regular-name token boundary

- Date: 2026-12-24
- Branch: `main`
- Scope: VM string-form `token` delimiter handling

## Finding

The core Lexer recognizes only bytes 0x80–0x9F as Binary Token introducers. Bytes 0xA0–0xFF are ordinary regular bytes. VM `hasBinaryTokenPrefix` previously used a broad >= 0x80 check, causing a high-byte regular name to be treated as binary and its following whitespace terminator to remain in the string remainder.

## Work

- [x] Narrow `hasBinaryTokenPrefix` to 0x80–0x9F.
- [x] Add `TestTokenStringHighRegularByteConsumesWhitespaceTerminator` to existing `vm/vm_test.go`.
- [ ] Await user-reported focused and full-suite validation on this revision.
- [ ] Continue the PLRM difference audit only where concrete evidence warrants changes.

## Validation

- No tests executed in this increment by the assistant.
- Prior full-suite pass applies to an earlier revision and is not evidence for this change.
- CI ignored.

## Progress

- Implementation and regression: complete.
- Validation: pending.
- Overall: 80%.
