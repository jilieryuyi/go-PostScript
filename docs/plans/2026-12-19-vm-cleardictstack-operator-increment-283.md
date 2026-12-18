# Increment 283 — cleardictstack and permanent dictionary protection

## Goal
Implement the PostScript `cleardictstack` operator and make permanent dictionary-stack preservation explicit.

## Specification basis
Adobe PostScript Language Reference, Third Edition: `cleardictstack` removes all dictionaries except permanent entries. LanguageLevel 2/3 retain systemdict, globaldict, and userdict; LanguageLevel 1 retains systemdict and userdict. This runtime currently initializes only systemdict and userdict and has no globaldict or LanguageLevel selector, so this increment preserves its existing two-entry permanent base. Do not fabricate globaldict support.

## Audit findings
- `InitializeDictionaries` pushes systemdict then userdict as the permanent base.
- `end` protects systemdict only when it is the sole remaining entry; the two-entry initialized base needs consistent protection.
- `cleardictstack` is not yet implemented.
- Increment 282 test audit found a stale `check` struct literal in `vm/vm_test.go` after its field was removed; fix this compile-time defect first.
- Tests remain consolidated in `vm/vm_test.go`.

## Scope
- Remove the stale test struct field from Increment 282 coverage.
- Register and implement `cleardictstack`.
- Preserve the initialized systemdict/userdict pair and remove all temporary dictionaries above it.
- Ensure no operand-stack mutation and no accidental removal of permanent entries.
- Add coverage for zero temporary scopes, multiple nested scopes, permanent-base identity, uninitialized/custom contexts, and subsequent name lookup / begin-end behavior as appropriate.
- Keep tests in `vm/vm_test.go`.

## Checklist
- [x] Audit PLRM permanent dictionary semantics and current initialization model.
- [x] Fix stale test struct literal left in Increment 282.
- [x] Add and register `cleardictstack`.
- [x] Implement clear-to-permanent-base behavior without inventing globaldict.
- [x] Add tests for nested scopes, permanent dictionary identity, and operand-stack non-interference.
- [x] Archive status and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; no local execution result is available.
- [x] Inspect available CI job steps; both latest observed workflows failed with empty step lists.

## CI inspection record
- Go CI run `50347864154` (job `test`) failed with an empty `steps` list.
- Runner Diagnostic run `50347864126` (job `Go validation on ubuntu-slim`) failed with an empty `steps` list.
- These runs correspond to commit `7cce51a028d377b31d7b4ee25e9c041159b5baab`; no workflow run is currently visible for the final test-only commit `88f584456d63d8f38e715344cfad3d9cee81d66e`.
- No test command execution is evidenced. gofmt, focused VM tests, and `go test ./...` remain unverified; CI runner failures are non-blocking.

## Validation policy
Never mark tests passed without actual command output. Empty GitHub Actions job steps are infrastructure failures, not evidence that tests ran.
