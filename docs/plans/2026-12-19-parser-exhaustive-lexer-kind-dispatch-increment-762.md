# Increment 762 — exhaustive lexer-kind parser dispatch matrix

- [x] Enumerate every currently declared `lexer.Kind` from `Illegal` through `Mark` and provide an explicit parser dispatch case.
- [x] Supply valid payloads and matching closers for all accepted atom/composite/BOS/homogeneous-array kinds; classify EOF, Illegal, and unmatched closers as syntax failures.
- [x] Assert accepted node kind, executable attribute, token identity/value, child count, cursor advancement, and depth restoration.
- [x] Assert rejected kinds preserve cursor/depth and unknown future numeric kinds fail closed.
- [ ] Keep the matrix in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: exhaustive dispatch regression matrix implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `3f3bc8327929832f86155abc8783fbab6c369afb`.

- CI result: Go CI #2588 and Runner Diagnostic #2202 failed; both jobs returned `steps=null` and `logs_url=null`, with no actionable diagnostic. CI failure does not block development.
