# Increment 758 — generated composite AST/token-stream correspondence

- [x] Extend the valid composite-stream fuzz invariant beyond node counts: recursively consume the generated token stream alongside the AST.
- [x] Assert every AST node retains the exact originating token, including kind, value, text, and source span.
- [x] Assert composite children appear in source order and each closing delimiter is consumed by its matching composite only.
- [x] Assert all generated tokens are consumed exactly once before the terminal EOF token.
- [ ] Keep the strengthened fuzz target in `parser/parser_test.go`; do not add a new test file.
- [ ] Run gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: fuzz invariant implemented; runtime verification pending.
- Runtime verification: pending; gofmt, fuzz seeds/focused fuzz, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `1c0829a13e2cdd142aa37c71e294bca063715c11`.

- CI result: Go CI #2584 and Runner Diagnostic #2198 failed; both jobs returned `steps=null` and `logs_url=null`, leaving no actionable diagnostics. CI failure does not block development.
