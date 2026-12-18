# VM control flow increment 82

Date: 2026-12-18

## Goal

Add core PostScript conditional and looping operators using the existing bounded execution stack, without recursively invoking Interpreter.Execute.

## Scope

- `if`, `ifelse`, `repeat`, `loop`, `exit`, `stop`, and `stopped`.
- Internal execution markers delimit loop and stopped scopes; markers are not user-visible operands.
- Validate operand types and scheduling capacity before consuming operands.
- Ensure execution budget is charged for dispatched operators and procedure objects as in the current interpreter model.
- Keep all VM tests in `vm/vm_test.go`.

## Tasks

- [x] P82-01: Inspect execution stack, operator registry, object kinds, and existing VM test conventions.
- [x] P82-02: Add private execution markers and safe stack-scope truncation helpers.
- [x] P82-03: Implement `if` and `ifelse` with operand-preserving validation.
- [x] P82-04: Implement `repeat` and `loop` with bounded scheduling.
- [x] P82-05: Implement `exit`, `stop`, and `stopped` scope semantics.
- [x] P82-06: Add tests for branch selection, zero/positive repeat counts, loop exit, nested loops, stop/stopped, invalid operands, and execution-budget exhaustion.
- [ ] P82-07: Run gofmt, go test ./..., race, vet, and targeted fuzz tests.
- [x] P82-08: Inspect Go CI and Runner Diagnostic; both latest jobs failed before runner startup.
- [ ] P82-09: Generate real Lexer / Parser coverprofiles and reach 100.0% statement coverage before acceptance.

## Validation

Implementation tasks P82-02 through P82-06 and CI diagnosis P82-08 are complete. Latest Go CI `50271819426` and Runner Diagnostic `50271819453` both report `runner_id: 0`, `steps: []` (runner infrastructure failure, not a Go test result). The container has Go 1.23.2 but cannot access GitHub to obtain the repository; gofmt, go test, race, vet, fuzz, and coverage remain unexecuted. Keep all changes on `main`.
