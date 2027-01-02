# Increment 2084 — partial-write retry duplication semantics

## Finding
Existing VM tests prove that a short write returns `io.ErrShortWrite` and preserves operands. Preserved operands do not imply that the write had no side effect: the writer may already have accepted a prefix, and the VM cannot roll that prefix back.

## Change
Extended `vm/vm_test.go` in the existing string-write test area:
- Added a stateful writer that accepts one byte on its first call and the complete buffer on its next call.
- Exercised both `writestring` and `writehexstring`.
- Verified the first attempt returns `io.ErrShortWrite` while retaining both operands.
- Verified executing the same operator again writes the entire original payload, so the first accepted prefix is duplicated (`ddata` and `44142` respectively).
- Verified the successful second execution consumes the operands.

This is an explicit regression/contract test for a non-rollbackable partial side effect, not a claim that blind retry is safe. No production change and no new test file.

## Validation
- [x] Regression coverage authored in existing VM test file.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI remain pending.
- Source commit: `c511de1de7cd854d6fc23a672f72e494ce3b64cf`.
- Go CI #5565 for the preceding source SHA `90017951` was queued without Runner steps at last inspection.

## Status
Regression authoring complete; runtime and hosted validation pending.
