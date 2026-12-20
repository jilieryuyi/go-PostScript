# Increment 1321 — Repair Parser regression test compilation and formatting

## Findings
Go CI #3472 logs showed the following defects still present in current main:
- gofmt rejected redundant blank lines / alignment in parser/parser_test.go.
- Three `node != (Node{})` checks did not compile because Node contains a slice.
- TestNewCopiesTokenRecordsBeforeCallerMutation referenced nonexistent `lexer.Token.Executable` fields.
- Lexer statement coverage was 100.0%; Parser did not compile, so no usable Parser coverage profile existed.

## Changes
- Replace the three Node comparisons with reflect.DeepEqual; reflect is already imported.
- Remove invalid Token.Executable literal, mutation, and snapshot assertion.
- Collapse redundant blank lines in the consolidated Parser test file.
- No additional test file created.

## Checklist
- [x] Inspect failing CI logs.
- [x] Fix three non-comparable Node checks.
- [x] Remove invalid Token.Executable references.
- [x] Clean redundant blank lines.
- [ ] Verify gofmt and Parser compilation in CI.
- [ ] Verify full tests, race, fuzz, vet, and 100.0% Lexer/Parser coverage on this commit.

## Validation
Changes are grounded in concrete CI diagnostics. Local Go execution was not available; no test pass is claimed.
