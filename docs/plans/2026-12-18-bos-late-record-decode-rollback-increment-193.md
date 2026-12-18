# Increment 193 — BOS late-record decode rollback

## Goal

Strengthen the BOS decode-error cursor contract beyond header/count failures: if validation fails in a later object record, the lexer must still leave the entire sequence payload unconsumed.

## Scope

- Add a focused table-driven test in the existing `lexer/lexer_test.go` BOS group.
- Construct a normal BOS with two object records: a valid first record and a malformed second record. Exercise a late-record validation error (e.g. reserved/invalid boolean fields) for token types 128–131 and both byte orders.
- Place CR/LF bytes in otherwise valid record data where possible, to ensure decoder inspection does not mutate lexer line accounting.
- Assert the LexError is anchored at the BOS introducer and the lexer cursor remains immediately after the sequence header (offset 4, line 1, column 5); assert payload bytes are unchanged.
- Avoid creating another test file or changing production code unless a real regression is found.

## Checklist

- [x] Add focused test to existing `lexer/lexer_test.go`.
- [ ] Run gofmt and focused BOS recovery test if Go execution is available.
- [ ] Run `go test ./...`; record actual output or unavailable environment.
- [x] Append result to `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- [ ] Record CI run evidence separately; CI infrastructure failures do not block development.
- [x] Commit all increment artifacts on `main`.

## Completion criteria

A late validation error in the second record leaves the lexer cursor at the first payload byte for all four BOS token variants. No test pass is claimed without actual Go command output.
