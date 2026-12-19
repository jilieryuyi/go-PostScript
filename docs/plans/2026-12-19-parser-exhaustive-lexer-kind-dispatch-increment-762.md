# Increment 762 — exhaustive lexer-kind parser dispatch matrix

- [ ] Enumerate every currently declared `lexer.Kind` from `Illegal` through `Mark` and provide an explicit parser dispatch case.
- [ ] Supply valid payloads and matching closers for all accepted atom/composite/BOS/homogeneous-array kinds; classify EOF, Illegal, and unmatched closers as syntax failures.
- [ ] Assert accepted node kind, executable attribute, token identity/value, child count, cursor advancement, and depth restoration.
- [ ] Assert rejected kinds preserve cursor/depth and unknown future numeric kinds fail closed.
- [ ] Keep the matrix in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
