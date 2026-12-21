# Increment 1886 — forall array/string operand overflow preserves current value

## Goal
Extend Increment 1885's dictionary-specific overflow regression to the width-one forall paths used by arrays and strings.

## Scope
- Add table-driven array and string cases to the existing vm/vm_test.go forall test group.
- Use a one-slot operand stack and an empty procedure.
- Verify the first iteration value remains intact when the next iteration reports ErrStackOverflow.
- No production change unless the regression exposes a concrete defect.

## Validation
- [ ] gofmt
- [ ] Focused test: go test ./vm -run TestForallSingleValueIterationOverflowPreservesCurrentValue
- [ ] Full go test ./...
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file and no production change.
- [ ] Local and hosted validation pending.
