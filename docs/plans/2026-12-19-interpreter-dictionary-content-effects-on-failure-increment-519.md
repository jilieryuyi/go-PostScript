# Increment 519 — Dictionary object mutations after execution failure

## Goal
Clarify the boundary between dictionary-stack rollback and mutations to dictionary objects when a later operator fails.

## Checklist
- [x] Inspect Execute's deferred cleanup, `def`, and dictionary mutation APIs.
- [x] Add focused table-driven coverage to existing `vm/vm_test.go` for both a new userdict entry and replacement of an existing entry.
- [x] Execute `/key 519 def` followed by a sentinel-failing operator.
- [x] Assert dictionary-stack identity and stack entries are restored.
- [x] Assert the new or replaced userdict value remains after failure.
- [x] No production change and no new test file.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome after the source commit: Runner Diagnostic Run 50415518607 and Go CI Run 50415518719 failed; job records expose `steps=null`, and log retrieval returned `BlobNotFound`. Root cause unknown.

## Findings
- `Interpreter.Execute` snapshots and restores the dictionary-stack slice (the active dictionary scopes).
- `operatorDef` mutates the current dictionary object through `Dictionary.Put`.
- The deferred rollback does not snapshot or restore dictionary-object contents. Therefore successful `def` effects persist when a later operator fails.
- This increment documents the existing behavior; it does not introduce transactional dictionary semantics.

## Implementation
- Added `TestExecuteDoesNotRollbackDictionaryContentsAfterLaterOperatorFailure` with subtests for insertion and replacement.
- Source commit: `12b14bed9707c97bd31b9f10cd810c06431234be`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: Runner Diagnostic Run 50415518607 and Go CI Run 50415518719 both failed; job steps were unavailable (`steps=null`) and logs returned `BlobNotFound`. Root cause unknown; CI failure does not block further development.
