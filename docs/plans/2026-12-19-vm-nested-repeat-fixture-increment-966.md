# Nested repeat fixture stack discipline — Increment 966

## Evidence

- CI for the current VM test suite reports `TestNestedRepeatExecutesDynamicExecutableArraysInOrder` ending with operand depth 3 instead of 1.
- The outer repeat body currently pushes an extra integer `1` before the inner repeat count and procedure.
- The inner executable array `[1 add]` consumes only the current top value; the extra literal remains on the operand stack on each outer iteration.
- This is a fixture construction error, not evidence that executable-array scheduling is wrong. The intended nested repeat computes four increments from an initial zero using two outer iterations and two inner iterations.

## Scope

- Continue directly on `main`.
- Remove the unintended extra literal from the existing nested-repeat test procedure body.
- Keep the regression test in `vm/vm_test.go`; no new file and no production change.

## Checklist

- [x] Archive plan before implementation.
- [x] Corrected the nested-repeat fixture's operand-stack setup.
- [x] Updated plan, status, and development log incrementally.
- [ ] Inspect fresh CI; unrelated failures remain separate.

## Implementation

- Removed the stray leading integer from the outer repeat procedure. The outer body now pushes only the inner repeat count and procedure, so `[1 add]` applies to the accumulator without leaving an unrelated operand behind.
- Test-only commit: `e8fc228`; no production code change and no new test file.
- Fresh CI pending.

## Acceptance

- Two outer iterations each run an inner repeat twice.
- Each inner execution of the dynamic executable array applies exactly one increment to the accumulator.
- Final operand stack contains exactly one integer, 4.
- No production code change or additional test file.
