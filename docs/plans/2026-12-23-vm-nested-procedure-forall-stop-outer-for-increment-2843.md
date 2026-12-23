# Increment 2843 — nested Procedure forall stop preserves outer For

**Date:** 2026-12-23  
**Branch:** main  
**Status:** Implemented; runtime validation pending user feedback

## Goal

Ensure Stop raised by an inner Procedure forall does not discard the continuation of an outer For loop.

## Implementation

- Added `TestStopInsideNestedProcedureForallPreservesOuterForContinuation` to existing `vm/vm_test.go`.
- The outer For iterates over 1 and 2. Each iteration runs an inner Procedure forall over 5 and 6; the callback raises Stop on 6.
- The stopped operator catches the inner Stop, then the outer For body records a marker and proceeds to its next iteration.
- Asserted exact operand order, execution stack cleanup, zeroed backing slots, and restoration of the context execution-stack reference.
- No production changes, new test files, or fixtures.

## Validation

- Static review completed.
- Go tests were not executed; awaiting user-reported full-suite result.
- CI results are ignored.

## Progress

- Regression implementation: complete.
- Static review: complete.
- Runtime validation: pending.
- Overall: approximately 90%.
