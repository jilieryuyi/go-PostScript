# Increment 1877 — invalid shared write counts preserve deferred EOF and pushback

## Goal
Ensure malformed Writer counts cannot corrupt wrapper input state on a shared ReadWrite file.

## Scope
- Reuse `sharedWriteCountStream` and the existing `object/object_test.go`.
- Cover negative and oversized writer counts after data+EOF and UnreadByte.
- Assert invalid-count diagnostics, retained deferred EOF and pushed-back byte, BytesAvailable, byte-before-EOF delivery, and open-file state.
- No production change unless a regression exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./object -run TestReadWriteFileInvalidWriteCountsPreserveDeferredEOFAndPushback`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted Go CI run `50867190659` created for test commit `5a8993ef`; its job is queued with no executed steps. This is pending, not passing.

## Progress
- [x] Table-driven regression added to existing `object/object_test.go`.
- [x] Test commit: `5a8993efa0e86e5c606425804e7c530ca1c83f28`.
- [ ] Local execution and hosted CI validation pending.
