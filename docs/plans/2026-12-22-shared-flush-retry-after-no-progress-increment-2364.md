# Increment 2364 — Shared File.Flush retry after reader no progress

## Goal
Cover the shared ReadWrite endpoint state transition where the writer-side Flush publishes staged bytes, the subsequent input drain exhausts its no-progress budget, and a later Flush retries without losing or duplicating the published bytes.

## Scope
- object/object_test.go only; keep the regression with the existing File tests.
- No production change unless the regression demonstrates a defect.

## Acceptance
- First Flush publishes staged output once and returns io.ErrNoProgress during input drain.
- The File remains open without committing EOF or Flush EOF ownership.
- Retry drains the published bytes exactly once and reaches EOF.
- The successful retry records Flush EOF ownership; subsequent Read returns stable EOF.

## Progress
- [x] Shared endpoint regression and test-local fixture added.
- [x] Static state-transition review.
- [x] Test commit: daf9ba7bf8195043a60deb73252d057e0c16a8a0.
- [ ] Focused and full local Go tests pending; connected GitHub file interface has no local Go shell. CI results ignored.

Estimated completion: 80% (test and static review complete; runtime validation pending).
