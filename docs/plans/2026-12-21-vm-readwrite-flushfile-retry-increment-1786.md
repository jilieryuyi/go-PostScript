# Increment 1786 — VM ReadWrite flushfile retry integration

## Goal
Verify that the PostScript flushfile operator preserves its operand and does not drain input when output Flush fails on a ReadWrite file, then retries successfully.

## Scope
- Add a regression to vm/vm_test.go using existing vmFlushWriter and vmDataAndErrorReader helpers.
- Assert output Flush failure leaves the file operand on the stack, does not read input, and does not close the file.
- Retry after removing the transient output error; assert output Flush repeats, input is drained through EOF, the operand is consumed, and the file remains open.
- Reuse existing helpers; no new test file/helper.

## Progress
- [x] Reviewed object-level ReadWrite Flush retry coverage and VM flushfile operand/error semantics.
- [x] Added TestFlushFileReadWriteRetriesBeforeDrainingInput.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 3a48ee12e8500d7a8f89b78455bba65dc01ad360.
