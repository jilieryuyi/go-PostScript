# Increment 1582 — bind binary-object-sequence cycle safety

## Goal
Prove that a cyclic executable array produced by Binary Object Sequence conversion is rejected by VM bind without mutating the reference-backed graph or consuming the procedure operand.

## Tasks
- [ ] Add one end-to-end BOS conversion + bind cycle regression to the existing vm/vm_test.go.
- [ ] Assert cycle diagnostics, graph identity preservation, and operand-stack preservation.
- [ ] Update development plan, status, and log.
- [ ] Verify hosted CI; run tests locally if an execution environment is available.

## Acceptance
The converted self-referential executable array is detected by bind, the original backing reference remains intact, and the procedure remains on the operand stack after failure.
