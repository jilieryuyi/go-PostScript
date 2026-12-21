# Increment 1647 — file token Binary Object Sequence boundaries

## Goal
Verify that file-form `token` consumes one complete PostScript Binary Object Sequence (BOS) as a single object, converts its top-level records correctly, and stops exactly at the declared sequence boundary.

## Scope
- A normal four-byte BOS header with one literal integer record.
- Runtime conversion to the expected one-element array and integer value.
- True result flag and preservation of the byte immediately after the declared BOS length.
- Reuse the existing VM test file.

## Implementation and validation
- [x] Add a normal-header BOS fixture with one integer record.
- [x] Assert file-form token returns one array object containing integer 42.
- [x] Assert the true flag and following sentinel byte remain correct.
- [x] Keep coverage in vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM test.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused BOS file-token regression committed directly to main; hosted validation pending.
