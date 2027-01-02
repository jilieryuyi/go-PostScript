# Increment 1885 — dictionary forall operand-stack overflow

## Goal
Exercise the second dictionary iteration when the first key/value pair remains on the operand stack and there is no room for the next pair.

## Scope
- Add a regression to the existing vm/vm_test.go only.
- Use a two-entry dictionary, an empty procedure, and an operand stack limit of two.
- Expect ErrStackOverflow on the next iteration and verify the first key/value pair remains intact.
- No production change unless the test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: go test ./vm -run TestForallDictionaryIterationOverflowPreservesCurrentPair
- [ ] Full go test ./...
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted CI run 50869610359 created for test commit ee79f3d8; current state: queued, conclusion: none (not yet validated).

## Progress
- [x] Regression added to existing VM test file.
- [x] Test commit: ee79f3d86387247b83c32f40a3736507d62c2624.
- [ ] Local execution and hosted CI validation pending.
