# Increment 400 — VM operand-stack copy 容量边界修复

## Goal
Fix the PostScript `n copy` stack-capacity off-by-one and lock down exact-capacity success/failure behavior.

## Finding
The current preflight checks `n > limit-len`, but `copy` consumes the count operand before pushing the duplicates. The resulting stack depth is `len-1+n`; therefore the correct check is `n-1 > limit-len` (for positive n). The old check incorrectly rejects valid copies when the stack is exactly full after the operation.

## Scope
- Correct capacity preflight without weakening overflow protection.
- Test one-item copy on a full stack, multi-item copy with exactly one free slot, and genuine overflow with unchanged operands.
- Reuse existing copy test in `vm/vm_test.go`; no new test file.
- Update plan, status, and development log.

## Checklist
- [x] Inspect operand stack limit semantics and `operatorCopy` mutation order.
- [x] Fix the capacity preflight using the post-pop stack growth calculation.
- [x] Add exact-capacity success and overflow atomicity tests in the existing VM copy test.
- [x] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution.
- [x] Inspect push CI: Go CI run 50386139778 and Runner Diagnostic run 50386139704 failed with `steps=null`; no validation steps ran. Classified as recurring CI/Runner infrastructure failure.
