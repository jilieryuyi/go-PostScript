# Increment 303 — Dictionary scope release and backing-slot integrity

## Goal
Strengthen VM dictionary-stack lifecycle regressions: removing temporary dictionary scopes must clear discarded backing-array references while preserving permanent systemdict/userdict entries and the exact remaining stack order.

## Audit
- `DictionaryStack.Pop` currently nils the last backing slot before shortening the slice.
- `operatorEnd` removes one temporary dictionary through Pop after validating permanent base metadata.
- `operatorClearDictStack` repeatedly pops temporary dictionaries while preserving the permanent base.
- Existing tests cover stack depth, dictionary identity/order, malformed-stack atomicity, permanent-base protection, and scope rollback, but do not directly assert that discarded backing-array slots no longer retain dictionary pointers after successful end/cleardictstack.

## Scope
- Add focused subtests to existing `vm/vm_test.go`; do not create a new test file.
- Exercise successful `end` and `cleardictstack` with initialized permanent dictionaries and multiple temporary scopes.
- Retain a full-capacity view of the dictionary stack backing array before mutation.
- Assert removed slots are nil, retained slots preserve exact pointer identity/order, and permanent dictionary metadata remains unchanged.
- Assert `end` and `cleardictstack` do not mutate unrelated operand-stack values.
- No production change unless tests expose a defect.

## Checklist
- [x] Audit dictionary-stack Pop, end, cleardictstack, and existing lifecycle tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestDictionaryScopeRemovalClearsBackingSlots` to existing `vm/vm_test.go`.
- [ ] Run gofmt and focused VM test if execution is available; otherwise report as unverified.
- [ ] Run `go test ./...` if execution is available; do not claim success without actual output.
- [x] Inspect GitHub Actions: Go CI run 50356784998 and Runner Diagnostic run 50356785111 failed; both jobs returned `steps: null`, and log downloads returned HTTP 404. Root cause is unknown; CI failure does not block continued development.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The regression must verify exact dictionary pointer identity and stack order after each operation, nil values in every discarded backing slot, preserved systemdict/userdict metadata, and unchanged operand stack contents.


## CI follow-up
- The test commit triggered Go CI run 50356784998 and Runner Diagnostic run 50356785111. Both concluded `failure`.
- Both job responses contained `steps: null`; downloading either job log returned HTTP 404. No test output or failure root cause is available.
- Local gofmt, focused VM test, and `go test ./...` remain unexecuted/unverified.
