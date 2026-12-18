# Increment 301 — Restore caller dictionary scopes after failed end

## Goal
Close a focused rollback gap in Execute: a successful `end` may pop a caller-owned temporary dictionary, and a later runtime error must restore the exact dictionary stack that existed at Execute entry.

## Audit
- Existing coverage verifies rollback when `begin` adds a scope and a later error occurs.
- Existing operator tests verify `end` removes temporary scopes and protects permanent systemdict/userdict.
- No focused Execute regression was found for the inverse transition: `end` removes a pre-existing caller scope, then a later operation fails.
- The deferred rollback in `Interpreter.Execute` explicitly snapshots dictionary entries to support this case; add a test to pin the contract rather than change production code without evidence.

## Scope
- Add a regression to existing `vm/vm_test.go`: pre-push a temporary dictionary, execute `end` followed by an undefined name, and verify the original dictionary stack entries and depth are restored.
- Verify the interpreter remains reusable after the failure.
- Keep all tests in existing module test file; no new test files.
- No production change unless the regression exposes a defect.

## Checklist
- [x] Audit existing begin/end and Execute rollback coverage.
- [x] Archive plan before implementation.
- [ ] Add end-then-error rollback regression.
- [ ] Fix any confirmed production defect, if found.
- [ ] Inspect diff and workflow outcomes.
- [ ] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. CI failure does not block development.
