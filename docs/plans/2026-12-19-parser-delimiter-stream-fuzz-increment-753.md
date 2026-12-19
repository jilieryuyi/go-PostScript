# Increment 753 — malformed delimiter-stream parser fuzzing

- [ ] Audit existing parser fuzz targets and delimiter/error-cache regression tests.
- [ ] Add a bounded fuzz target that generates arbitrary PostScript composite delimiter streams mixed with representative atomic tokens, illegal tokens, unknown token kinds, and EOF placement variants.
- [ ] Exercise arrays, procedures, dictionaries, mismatched closers, premature EOF, missing EOF, and tokens after EOF.
- [ ] Assert Parse never panics and repeated calls return the same cached result/error outcome without changing parser cursor state after the first call.
- [ ] Keep the fuzz target in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, fuzz seeds, focused fuzzing, parser/full tests, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Review CI separately; CI failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
