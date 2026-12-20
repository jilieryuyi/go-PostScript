# Increment 1359 — DictionaryStack Pop reference-release regression

Date: 2026-12-20
Branch: `main`

## Starting evidence
- Go CI run `50588024305` is associated with source commit `cd7cb716b7b1adf6c74d8853e48d1ad595690c8c`.
- Its `test` job `156095524800` remains `queued`; the steps endpoint returns an empty list and the logs endpoint reports `BlobNotFound`. This is unavailable runner output, not a test failure.
- `DictionaryStack.Pop` currently sets the removed backing-array slot to nil before truncating the slice.
- Existing `TestDictionaryStackPushPopAndShadowLookup` verifies pop semantics but does not assert the removed backing slot is nil.
- VM tests remain grouped in `vm/vm_test.go`.

## Plan

| Item | Work | Status |
|---|---|---|
| 1359.1 | Inspect current CI job, steps, and logs | [x] Complete — queued; no steps; logs unavailable |
| 1359.2 | Add a regression assertion that Pop clears the removed backing-array slot | [ ] Pending |
| 1359.3 | Keep test in existing `vm/vm_test.go` | [ ] Pending |
| 1359.4 | Run focused/full Go tests and inspect new CI | [ ] Pending — no local Go execution available |
| 1359.5 | Update plan/status with actual test evidence | [ ] Pending |

## Guardrails
- Stay on `main`.
- Do not split VM tests into another file.
- Preserve current Pop behavior unless a test demonstrates a defect.
- Do not mark unexecuted tests as passed.


## Progress update
- [x] Added the backing-slot release assertion to `TestDictionaryStackPushPopAndShadowLookup` in the existing `vm/vm_test.go`.
- [x] Source/test commit: `cf3cc24b244e5142c4741fe7e564d804e9344e31`.
- [x] New CI run #50588178710 detected; test job #156096003242 is queued.
- [ ] Inspect actual job steps/logs after the runner starts.
- [ ] Execute focused/full Go tests and record results; not yet run.
