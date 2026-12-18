# Increment 321 — Deep mixed dictionary scope mutations

## Goal
Verify name shadowing and restoration across several distinct nested dictionaries, including undef/redefinition, then trigger an execution error and confirm dictionary-stack rollback while completed dictionary mutations and operand effects remain consistent.

## Audit
- Existing tests cover two-level shadowing, nearest-scope store/load/where, undef/reinsert, and basic rollback separately.
- Missing focused combined coverage: three distinct nested dictionaries, undef revealing the next outer definition, redefinition in the same dictionary, successive end restoration, a second entry/definition cycle, and a later error that rolls back only the dictionary stack.

## Scope
- Extend existing `vm/vm_test.go`; no new test file.
- Use userdict plus three distinct temporary dictionaries A/B/C.
- Define one name at each level; undef C and verify B is visible; redefine C and verify C is visible; end C and B to reveal B then A; undef A to reveal userdict.
- Re-enter A, commit a new value, then trigger undefined-name failure.
- Assert dictionary stack identities and permanent base restore, Current/Find/Lookup agree, committed dictionary mutations persist, and completed lookup operands remain.
- No production changes unless the test reveals a real defect.

## Checklist
- [x] Audit existing nested shadowing, undef/reinsert, and execution rollback tests.
- [x] Add focused integration test to existing `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused VM test, and `go test ./...`; if unavailable, mark validation unverified.
- [ ] Inspect CI results; do not block development on runner infrastructure failures.
- [ ] Update development plan, status, and log.

## Validation
Check each shadowing transition, dictionary contents after undef/redefinition, exact permanent stack restoration after error, Current/Find/Lookup, completed operand effects, and execution-stack cleanup.
