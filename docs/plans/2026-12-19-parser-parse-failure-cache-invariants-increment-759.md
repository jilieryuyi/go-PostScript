# Increment 759 — Parse failure cache and cursor invariants

- [x] Add a table-driven regression matrix for representative top-level failure paths: missing EOF, trailing tokens after EOF, unexpected closers, illegal/unknown token kinds, malformed atomic payloads, malformed binary/homogeneous arrays, mismatched composites, unterminated dictionaries, and depth overflow.
- [x] For each case, assert `Parse` returns a nil Program and a `*SyntaxError` (or the documented syntax error), and a repeated call returns the identical cached error instance.
- [x] Assert the parser cursor remains stable across the repeated call and matches the expected failure boundary; assert nesting depth returns to zero.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: regression matrix implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `f155d504bed2d428b4f7b26fd5b31a85d2e9cc72`.

- CI result: Go CI #2585 and Runner Diagnostic #2199 failed; both jobs returned `steps=null` and `logs_url=null`, with no actionable diagnostic. CI failure does not block development.
