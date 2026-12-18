# Core operator registry increment 76

Date: 2026-12-18

## Goal

Introduce an extensible operator dispatch layer and the first useful PostScript core operators while preserving bounded execution accounting.

## Implementation

- Added `vm/operator.go` with `OperatorFunc`, `OperatorRegistry`, registration validation, duplicate rejection, lookup, and execution.
- Added a standard registry containing `dup`, `exch`, `pop`, `clear`, `add`, `sub`, `mul`, and `div`.
- Every known operator invocation consumes one execution-budget tick before calling its implementation. Unknown names do not consume budget.
- Stack operators validate required operands before mutation. Numeric operators validate operand types and division-by-zero before mutation.
- Integer add/subtract/multiply use exact big-integer intermediates; in-range results remain int64 and overflow results promote to real. Division returns real.
- Extended the existing `vm/vm_test.go`; no additional test file was created. README documents scope and known limitations.

## Increment tasks

- [x] P76-01: Define extensible operator function and registry.
- [x] P76-02: Implement registration validation, duplicate protection, and unknown-operator handling.
- [x] P76-03: Implement dup, exch, pop, and clear.
- [x] P76-04: Implement add, sub, mul, and div with operand validation.
- [x] P76-05: Preserve exact integer arithmetic and promote overflow results.
- [x] P76-06: Add consolidated tests for registry, stack operators, numeric operators, error atomicity, and budget accounting.
- [x] P76-07: Update README and trigger Go CI / Runner Diagnostic.
- [ ] P76-08: Run gofmt, go test ./..., race, vet, fuzz, and collect real coverprofiles.
- [ ] P76-09: Verify Lexer / Parser statement coverage reaches 100.0% from actual coverprofiles.

## Validation and limitations

- Go CI run `50269113932` and Runner Diagnostic run `50269113824` failed with job `steps: null`; no Go command ran.
- Local clone was attempted but blocked because the environment could not resolve github.com. No local test or formatting result is claimed.
- The registry dispatches by explicit operator name. Executable-name resolution, procedure execution, dictionary operators, and full PostScript numeric semantics remain future work.
- Lexer / Parser coverage remains unmeasured and unaccepted without real coverprofiles.

## Completion

The operator registry and first core operators are committed on main. Runtime validation and 100% Lexer / Parser statement coverage remain pending.
