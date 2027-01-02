# Increment 1683 — Stable EOF after staged BOS recovery

## Checklist
- [x] After recovery through two malformed BOS records and a final valid BOS, call All() again.
- [x] Assert exactly one EOF token.
- [x] Assert EOF start and end positions are stable at the end of input.
- [x] Cover normal/extended headers and BOS encodings 128–131.
- [x] Keep coverage in lexer/lexer_test.go.
- [ ] Run focused and full validation gates; repair evidenced CI failures.

## Status
Test commit: e556359eead389e9bab7abef37b7186fc85dc45a. Plan commit: 746f7b1864e32cd104f9a909d4ecfc7f2001e913. Hosted validation pending.
