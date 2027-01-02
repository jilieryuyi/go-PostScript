# Increment 513 — Interpreter nested-scope String-key store/undef integration

## Goal
Add a single interpreter-level regression workflow that composes nested dictionary lookup, String/LiteralName key equivalence, store's nearest-binding update, explicit-dictionary undef, and fallback to an outer definition.

## Checklist
- [x] Inspect begin/end/def/load/store/undef and existing nested-scope tests.
- [x] Define an outer LiteralName binding and an inner String-key alias.
- [x] Execute nested begin, load, store via String alias, undef inner alias, and load fallback through the interpreter.
- [x] Verify the inner entry was updated before removal and absent after undef.
- [x] Verify the outer binding is visible after inner undef and remains intact after end.
- [x] Verify interpreter operand results and dictionary stack restoration.
- [x] Reuse vm/vm_test.go; no new test file.
- [ ] Run gofmt and focused/full Go tests.

## Validation policy
Tests must assert actual interpreter behavior and state transitions. Do not claim local tests passed unless executed. CI failures do not block further work; record only observed status and logs.

## Progress
- Added TestInterpreterNestedScopeStringKeyStoreUndefRestoresOuterBinding to vm/vm_test.go.
- The test composes interpreter begin/load/store/undef/end and verifies alias-based nearest-scope updates, outer-binding restoration, operand results, and dictionary-stack identity.
- No production changes were needed.

- CI for test commit 8fb894eda09379df930d6e2028ef58349f861007: Go CI Run 50414036347 and Runner Diagnostic Run 50414036155 both failed. Their job records expose steps=null and logs_url=null; root cause is unknown.
