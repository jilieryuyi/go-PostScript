# Increment 318 — Permanent dictionary protection and bootstrap atomicity

## Goal
Close the remaining explicit test gaps around the permanent systemdict/userdict pair: repeated begin/end of permanent dictionary objects, and direct InitializeDictionaries failure when the dictionary stack cannot hold both permanent entries.

## Audit
Existing tests already cover:
- end removes userdict at most and refuses to remove systemdict;
- corrupted/partial permanent metadata causes end/cleardictstack failure atomically;
- interpreter construction skips bootstrap when capacity is below two;
- completed userdict definitions survive Execute failure while stack identities and permanent metadata remain intact.
The gap is direct bootstrap failure via InitializeDictionaries at capacity 0/1, plus explicit repeated begin/end of the exact permanent dictionary pointers.

## Scope
- Extend existing `vm/vm_test.go`; no new test file.
- Add a table-driven direct InitializeDictionaries test for capacities 0 and 1, asserting no dictionary stack or metadata mutation.
- Add a repeated permanent-reference test: begin systemdict and userdict again as temporary scopes, end each one, and verify permanent base depth, order, and pointer identities are unchanged.
- No production changes unless tests expose a defect.

## Checklist
- [x] Audit current permanent-dictionary protection, bootstrap, and Execute rollback tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestInitializeDictionariesCapacityFailureIsAtomic` and `TestBeginEndRepeatedPermanentDictionaryReferencesPreserveBase` to existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; not executed in this session, so runtime validation remains unverified.
- [x] CI follow-up for test commit `0cbf43c65940510d24c0ad556a6b0ef02b8de5d2`: Go CI run `50362775720` and Runner Diagnostic run `50362775691` both failed; jobs `155368916134` and `155368900122` returned empty `steps: []`. No test command ran; classify as runner/job startup infrastructure failure, not a code-test failure.
- [x] Update development plan, status, and log.

## Validation
Prove failed direct initialization leaves stack and metadata untouched, and repeated references to systemdict/userdict can be popped only above the protected two-entry base.
