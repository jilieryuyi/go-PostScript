# Increment 1654 — file token invalid BOS reference atomicity

## Goal
Verify that a structurally complete BOS sequence containing an out-of-range array reference fails atomically when read through file-form `token`.

## Scope
- One array record references an offset beyond the declared object table.
- Preserve the original file operand on failure.
- Keep the file open for this non-EOF malformed-reference error.
- Verify the parser consumed exactly the BOS payload and left the following sentinel available.
- Keep tests in vm/vm_test.go.

## Implementation and validation
- [x] Add out-of-range BOS array-reference fixture.
- [x] Assert token returns an error without changing the operand stack.
- [x] Assert non-EOF malformed-reference handling does not close the file.
- [x] Assert the byte after the declared BOS payload remains readable.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused malformed-reference recovery coverage committed directly to main; hosted validation pending.
