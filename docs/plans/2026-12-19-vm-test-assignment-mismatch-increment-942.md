# VM test compile regression repair — Increment 942

## Evidence

Go CI #2879, run against commit `37f2dc5`, reports a compile-time assignment mismatch in `vm/vm_test.go`: a slice element is a single value, but the test binds it as two return values (`got, peekErr := slice[index]`). This is separate from the earlier fixed out-of-scope `peekErr` reference.

## Scope

- Correct the test to read the slice element as one value.
- Keep the test in the existing `vm/vm_test.go`; do not add a test file.
- Recheck CI after the fix; keep BOS/Parser failures independently tracked.

## Checklist

- [x] Inspect CI #2879 and locate the exact compile diagnostic.
- [x] Archive the plan before implementation.
- [x] Fix the invalid two-value slice assignment; a slice index yields one value.
- [x] Update status/log; Go CI #2882 is queued for the fix commit.

## Acceptance

The identified VM test compile error is removed; broader package tests and coverage remain subject to CI verification.
