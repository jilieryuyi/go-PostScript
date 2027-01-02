# CI formatting and package compile repair — Increment 938

## Goal

Clear the current CI formatting and vet/build blockers so the test suite can execute on the current main branch.

## Evidence

Go CI #2864 on commit `dd82945c2a0309af529c3a5067456f436e7245dc`:
- gofmt reports `parser/parser_test.go` and `vm/vm_test.go`.
- vet/build reports `object/object_test.go` references undefined `view`, and `vm/vm_test.go` uses a two-value assignment from a one-value slice index.
- Parser tests now compile far enough to run and expose numerous independent semantic/fixture failures; those are not hidden or waived by this build repair.

## Scope

- Fix the two compile blockers in existing Object and VM test files.
- Run gofmt on all Go source files using a temporary one-shot workflow, then remove that workflow.
- Keep tests grouped in existing module test files.
- Record the Parser/lexer functional failures separately for follow-up increments.

## Checklist

- [x] Inspect current main and capture exact CI diagnostics.
- [x] Archive this plan before implementation.
- [x] Fix Object test local declaration and VM stack index assertions.
- [ ] Run gofmt over repository Go files and commit formatted sources.
- [x] Removed the temporary formatting workflow after successful completion.
- [x] Update development plan/status/log and this plan.
- [x] Verified Go CI #2869: gofmt passes; package tests, race, and 100% coverage gates still fail independently.

## Acceptance

Current Go source passes the repository gofmt gate and the two known vet/build errors are removed; full tests and coverage may still fail independently.
