# Increment 1340 — Resolver parity fuzz lexer-error contract

Date: 2026-12-20
Target branch: `main`
Base: `7f26c76ff281b13e96b7cc4fc2405fedbc14536f`

## Evidence

`ParseSourceWithSystemNameResolver` first runs `lexer.New(source).All()` and returns immediately on a lexer error. It cannot invoke Parser-stage Resolver callbacks when tokenization fails. The resolver parity fuzz test's `lexErr != nil` branch incorrectly expected a prefix of Resolver callbacks, even though the public API and explicit pipeline both return before constructing/running a Parser.

## Plan

- [x] Change the fuzz branch's diagnostic from resolver error to lexer error.
- [x] Assert both public and explicit paths make zero Resolver callbacks after lexical rejection.
- [x] Remove the impossible expected-callback-prefix calculation from the lexer-error branch.
- [ ] Run the focused fuzz corpus and Parser tests on the exact commit.
- [ ] Verify the queued CI run and continue fixing only failures reproduced on current source.

## Files

- `parser/parser_test.go`: correct lexer-error branch only.
- `docs/plans/2026-12-20-parser-resolver-lexer-error-contract-increment-1340.md`: incremental archive.
- Development plan/status/log: updated.
