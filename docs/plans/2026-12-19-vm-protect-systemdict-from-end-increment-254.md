# Increment 254 — protect the base system dictionary from end

## Goal
Enforce the PostScript dictionary-stack invariant that the interpreter's base `systemdict` cannot be removed by the `end` operator.

## Finding
- `NewInterpreter` initializes `systemdict` and `userdict` as the bottom two dictionaries.
- `operatorEnd` currently checks only for an empty stack and can pop `systemdict` after `userdict` has been removed.
- This leaves a successfully running interpreter with no base system dictionary and violates dictionary-stack underflow semantics.

## Scope
- Add a dedicated `ErrDictStackUnderflow` sentinel.
- In an initialized interpreter, reject `end` when only the base system dictionary remains; do not mutate the dictionary stack on failure.
- Preserve behavior for standalone contexts that have no initialized base system dictionary.
- Update/add tests in existing `vm/vm_test.go`; no new test file.
- No unrelated VM changes.

## Checklist
- [x] Inspect current VM dictionary-stack bootstrap and `end` implementation.
- [x] Confirm current tests cover popping an uninitialized standalone stack but not protection of initialized `systemdict`.
- [x] Add `ErrDictStackUnderflow` as a dedicated sentinel.
- [x] Make `end` reject removal of the base `systemdict` in initialized interpreters.
- [x] Add `TestEndProtectsInitializedSystemDictionary` in the existing `vm/vm_test.go`.
- [x] Verify successful removal of `userdict`, rejection of the next `end`, and unchanged base stack state on failure.
- [x] Update cumulative development records and archive plan.
- [x] Inspect commits and CI status.

## Validation
- Run formatting/tests only if an execution environment is available; do not claim unexecuted tests passed.
- CI failures are diagnostic and do not block subsequent increments.

## Status
Implementation and documentation are committed. Runtime Go test execution remains unavailable in this environment; CI Go run 50336034166 failed with an empty job-step list and Runner Diagnostic 50336034046 failed; no test execution evidence is available, so no passing test claim is made.
