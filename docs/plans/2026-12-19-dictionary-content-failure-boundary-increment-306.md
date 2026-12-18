# Increment 306 — Dictionary content side-effect boundary on Execute failure

## Goal
Specify whether dictionary mutations completed before a later runtime error are transactional. The VM currently snapshots dictionary-stack membership, not dictionary object contents; this increment makes that boundary explicit.

## Audit
- Execute restores dictionary-stack entries on failure to undo scope pushes/pops, while operand effects already completed are intentionally preserved.
- Dictionary objects are shared references. A `def` completed before a later undefined-name error should remain visible in the permanent user dictionary; rolling back stack membership must not silently imply deep dictionary-content rollback.
- Existing failure tests cover dictionary-stack membership and operand effects, but not persistent dictionary contents.

## Scope
- Add one focused regression to existing `vm/vm_test.go`; no new test file.
- Execute a program that defines a name in userdict and then raises `ErrUndefinedName`.
- Verify the original error remains discoverable, permanent dictionary-stack identities/depth and metadata remain intact, the completed definition remains in userdict, and a subsequent Execute resolves the definition successfully.
- Verify no unexpected operand residue remains after the definition and failed lookup.
- No production change unless the test exposes a mismatch with the established non-transactional side-effect model.

## Checklist
- [x] Audit existing Execute failure rollback semantics and dictionary definition operators.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestExecuteFailurePreservesCompletedPermanentDictionaryDefinition` to existing `vm/vm_test.go`.
- [ ] Run gofmt and focused VM test if execution is available; otherwise mark unverified.
- [ ] Run `go test ./...` if execution is available; do not claim success without actual output.
- [ ] Inspect GitHub Actions; CI failure does not block continued development.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test distinguishes dictionary-stack rollback from dictionary-content rollback: scope membership and stack pointers are restored, but an already completed `def` remains visible and usable after the failed Execute.
