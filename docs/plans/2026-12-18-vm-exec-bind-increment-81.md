# VM exec and bind semantics increment 81

Date: 2026-12-18

## Goal

Correct procedure-object handling and add the core execution operators `exec` and `bind`. A procedure literal encountered in source must remain an operand object (for example, the procedure in `/f { ... } def`); execution happens when it is invoked by `exec` or resolved through an executable name.

## Implementation

- Add an active execution-stack reference to ExecutionContext for the duration of Interpreter.Execute.
- Add a bounded scheduling helper that expands procedures and executable arrays in source order without recursive Interpreter.Execute calls.
- Change source-level procedure handling to push procedure objects onto the operand stack.
- When executable names resolve to procedure objects or executable arrays, schedule their contents for execution.
- Implement `exec` for procedure, executable array, and ordinary objects while preserving stack state on scheduling errors.
- Implement recursive `bind` for procedure bodies: replace executable names that currently resolve to OperatorKind values with those operator objects; preserve non-operator names and literal names.
- Keep VM tests in vm/vm_test.go and correct the earlier procedure execution test to reflect literal-procedure semantics.

## Increment tasks

- [x] P81-01: Inspect parser/object procedure executable attributes and current VM dispatch.
- [x] P81-02: Add bounded scheduling for procedures and executable arrays.
- [x] P81-03: Correct source procedure literals to push on the operand stack.
- [x] P81-04: Implement `exec` with stack-preserving capacity checks.
- [x] P81-05: Implement recursive `bind` against current dictionary lookup.
- [x] P81-06: Add regression tests for literal procedures, explicit exec, executable-name invocation, nested binding, and unchanged non-operator names.
- [ ] P81-07: Run gofmt, go test ./..., race, vet, and targeted fuzz tests.
- [x] P81-08: Inspect Go CI / Runner Diagnostic; latest runs failed before job startup and are recorded below.
- [ ] P81-09: Generate real Lexer / Parser coverprofiles and reach 100.0% statement coverage before acceptance.

## Validation and limitations

- All work is committed directly to main.
- The implementation uses the existing object.Children representation for parser-produced composite objects; executable array support is limited to objects whose executable attribute and Children are already populated.
- `bind` binds only names that resolve to OperatorKind objects; it does not freeze arbitrary dictionary values or emulate implementation-specific packed-array optimization.
- Implementation tasks P81-02 through P81-06 are complete. Tests, formatting, race, vet, fuzz, and coverage remain pending until a Go execution environment is available. No validation is claimed as passed.

## Completion

Implementation and validation tasks will be marked separately as evidence becomes available.
