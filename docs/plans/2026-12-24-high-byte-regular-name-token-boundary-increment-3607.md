# Increment 3607 — high-byte regular-name token boundary

- Date: 2026-12-24
- Branch: `main`
- Scope: VM string-form `token` delimiter handling

## Finding

The core Lexer recognizes only bytes 0x80–0x9F as Binary Token introducers. Bytes 0xA0–0xFF are ordinary regular bytes. VM `hasBinaryTokenPrefix` previously used a broad >= 0x80 check, causing a high-byte regular name to be treated as binary and its following whitespace terminator to remain in the string remainder.

## Work

- [x] Narrow `hasBinaryTokenPrefix` to 0x80–0x9F.
- [x] Add `TestTokenStringHighRegularByteConsumesWhitespaceTerminator` to existing `vm/vm_test.go`.
- [x] User reports `go test ./... -json -timeout=300s` passed completely on this revision; accepted without rerunning.
- [x] Close validation and hand off to the next PLRM scanner-boundary audit increment.

## Validation

- Full suite: PASS (user-reported for current `main`; not rerun).
- The reported pass validates the high-byte regular-name correction and regression.
- CI ignored.

## Progress

- Implementation and regression: complete.
- Validation: PASS (user-reported).
- Overall: 100%.


## Validation update

- User reports `go test ./... -json -timeout=300s` passed on the Increment 3607 implementation revision. Increment 3607 is VERIFIED / 100%.
- Increment 3608 extends the same regression to all bytes 0xA0–0xFF in the existing `vm/vm_test.go`; validation for this expanded matrix is pending.
