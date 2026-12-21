# Increment 1659 — BOS empty-string offset semantics in file token

## Goal
Exercise the BOS empty-string offset rule end-to-end through file-form `token` and runtime object conversion.

## Scope
- A zero-length string record with an all-ones unused offset.
- Verify successful conversion to an empty runtime `object.String`.
- Verify the token success flag and following sentinel.
- Keep coverage in vm/vm_test.go.

## Implementation and validation
- [x] Add zero-length string record with deliberately out-of-range unused offset.
- [x] Assert successful runtime string conversion and empty byte content.
- [x] Assert true flag and exact post-sequence sentinel.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Empty-string unused-offset file-token integration coverage committed directly to main; hosted validation pending.
