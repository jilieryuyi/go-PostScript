# Increment 1646 — file token binary payload boundaries

## Goal
Verify that file-form `token` handles LanguageLevel 2/3 binary tokens as opaque payloads and never mistakes payload bytes for PostScript delimiters or another binary token.

## Scope
- Decode a big-endian binary int32 from a file.
- Decode a binary string whose payload contains a parenthesis delimiter and a binary-token introducer byte.
- Verify the following sentinel byte remains unread after the complete encoded token.
- Reuse the consolidated VM test file.

## Implementation and validation
- [x] Add binary int32 file-token coverage.
- [x] Add binary string opaque-payload coverage with delimiter/high-bit bytes.
- [x] Assert runtime kind/value, true flag, and exact following stream byte.
- [x] Keep tests in vm/vm_test.go; no additional test file or helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; repair evidenced failures and continue development.

## Progress
Focused regression tests committed directly to main; hosted validation pending.
