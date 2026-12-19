# Increment 758 — generated composite AST/token-stream correspondence

- [ ] Extend the valid composite-stream fuzz invariant beyond node counts: recursively consume the generated token stream alongside the AST.
- [ ] Assert every AST node retains the exact originating token, including kind, value, text, and source span.
- [ ] Assert composite children appear in source order and each closing delimiter is consumed by its matching composite only.
- [ ] Assert all generated tokens are consumed exactly once before the terminal EOF token.
- [ ] Keep the strengthened fuzz target in `parser/parser_test.go`; do not add a new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: planned.
- Runtime verification: pending.
- Branch: `main`.
