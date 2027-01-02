# Increment 2845 — nested Procedure forall stop preserves outer Array forall

**Date:** 2026-12-23  
**Branch:** main  
**Status:** Implemented; runtime validation pending user feedback

## Goal

Ensure Stop raised by an inner Procedure forall does not discard an outer Array forall continuation.

## Implementation

- Added `TestStopInsideNestedProcedureForallPreservesOuterArrayForallContinuation` to existing `vm/vm_test.go`.
- The outer Array contains two integers. Each outer callback runs an inner Procedure forall over 5 and 6; the inner callback raises Stop on 6.
- The stopped operator catches the inner Stop, after which the outer Array forall must process its second element.
- Asserted exact operand ordering, execution-stack cleanup, zeroed backing slots, and restoration of the context execution-stack reference.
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
