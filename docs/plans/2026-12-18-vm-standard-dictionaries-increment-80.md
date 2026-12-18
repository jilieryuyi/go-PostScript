# VM standard dictionary bootstrap increment 80

Date: 2026-12-18

## Goal

Initialize the standard PostScript dictionary environment and represent built-in operators as executable operator objects stored in systemdict. Keep userdict above systemdict so normal name lookup and definitions follow dictionary-stack order.

## Implementation

- Add the object-model OperatorKind for executable built-in operator references.
- Add deterministic OperatorRegistry.Names enumeration.
- Add ExecutionContext.InitializeDictionaries to create systemdict and userdict, populate systemdict with operator objects, and push them in the correct lookup order.
- NewInterpreter bootstraps dictionaries when the supplied dictionary stack is empty and has room for both standard dictionaries. Caller-provided non-empty stacks are preserved; undersized stacks remain usable without implicit bootstrap.
- Add systemdict and userdict operators.
- Resolve systemdict OperatorKind values directly through OperatorRegistry without charging an extra name-resolution step.
- Keep all VM regression tests in vm/vm_test.go.

## Increment tasks

- [x] P80-01: Add object.OperatorKind and its string representation.
- [x] P80-02: Add deterministic operator-name enumeration.
- [x] P80-03: Implement standard systemdict/userdict creation and stack ordering.
- [x] P80-04: Populate systemdict with executable operator objects.
- [x] P80-05: Bootstrap dictionaries for an empty eligible interpreter context.
- [x] P80-06: Add systemdict and userdict access operators.
- [x] P80-07: Add tests for standard dictionary initialization, operator entries, execution, access operators, and preservation of caller-owned stacks.
- [ ] P80-08: Run gofmt, go test ./..., race, vet, and targeted fuzz tests.
- [ ] P80-09: Inspect Go CI / Runner Diagnostic; infrastructure failures do not block development.
- [ ] P80-10: Generate real Lexer / Parser coverprofiles and reach 100.0% statement coverage before acceptance.

## Validation and limitations

- Changes are committed directly to main.
- Latest Go CI run `50270584872` and Runner Diagnostic `50270584978` both failed before job startup (`runner_id: 0`, `steps: []`). This is runner infrastructure evidence, not a Go test result. No local Go execution is available through the current GitHub integration; formatting, tests, race, vet, fuzz, and coverage are not claimed as passed.
- Automatic bootstrap is applied only when the dictionary stack is empty and its configured capacity is at least two. A caller-provided non-empty stack is preserved; a smaller stack remains available for constrained/unit contexts.
- userdict currently has a fixed capacity of 1024 entries. Full PostScript access attributes, save/restore semantics, bind, and protected systemdict stack behavior remain future work.
- Lexer / Parser 100.0% statement coverage remains pending real profile evidence.

## Completion

Implementation tasks P80-01 through P80-07 are complete. Validation and coverage acceptance remain pending.
