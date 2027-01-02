# Increment 2366 — Shared Pushback Coalescing After a Transient Empty Read

## Goal
Exercise a shared ReadWrite stream after a data-bearing EOF: push back the final byte, append new data, then make the underlying reader return `0, nil` during the coalesced read. The wrapper must preserve its coalescing permission so the next Read can obtain the appended bytes.

## Scope
- Existing `object/object_test.go` File tests only.
- No production change unless the regression demonstrates a defect.

## Acceptance
- Data-bearing EOF is deferred; UnreadByte retains the final byte.
- A successful shared Write reopens the input epoch and enables coalescing.
- A coalesced Read returns the pushback byte while preserving coalescing after one `0, nil` result.
- The next Read returns appended data exactly once, followed by EOF.

## Progress
- [x] Regression test added and statically reviewed.
- [x] Test commit: 7ca44ba94800b92516a3679c074bcc66feb31409.
- [ ] Focused and full local Go tests pending; GitHub file interface has no local Go shell. CI results ignored.

Estimated completion: 80% (test and static review complete; runtime validation pending).
