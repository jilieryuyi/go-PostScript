# Increment 2842 — nested Procedure forall stop preserves outer Repeat

**Date:** 2026-12-23  
**Branch:** main  
**Status:** Implemented; runtime validation pending user feedback

## Goal

Verify that Stop raised by an inner Procedure forall is caught without discarding the continuation of an outer Repeat.

## Scope

- Outer Repeat executes twice.
- Each iteration runs an inner Procedure forall over `[5 6]`.
- The inner callback raises Stop when it processes the second element.
- The stopped scope catches the stop, after which the outer Repeat must perform its next iteration.

## Implementation

- Added `TestStopInsideNestedProcedureForallPreservesOuterRepeatContinuation` to existing `vm/vm_test.go`.
- Asserted exact operand ordering, both Repeat iterations, stopped result, execution-stack cleanup, zeroed backing slots, and context stack restoration.
- No production changes, new test files, or fixtures.

## Validation

- Static review completed.
- Go tests were not executed; the user-reported full-suite pass for the previous increment was not repeated.
- Awaiting user test feedback. CI results are ignored.

## Progress

- Regression implementation: complete.
- Static review: complete.
- Runtime validation: pending.
- Overall: approximately 90%.
