# Increment 233 — resolver-aware source parsing failure contract

## Goal
Cover the end-to-end failure boundary when source contains a valid binary system-name reference followed by malformed PostScript text.

## Scope
- [ ] Inspect lexer resolver timing and existing ParseSource tests.
- [ ] Add one focused test in existing `parser/parser_test.go`.
- [ ] Assert the resolver is invoked for the valid BOS name before the later lexical failure.
- [ ] Assert ParseSourceWithSystemNameResolver returns a nil Program and preserves the exact `*lexer.LexError` position/message; no partial AST escapes.
- [ ] Keep tests consolidated; no new test file and no production change unless the test exposes a defect.
- [ ] Update plan, status, log, and parser coverage records.
- [ ] Record actual validation availability; never claim unexecuted tests passed.

## Acceptance
- The test exercises the resolver-aware source API and its lexical-error propagation boundary.
- Existing tests remain in `parser/parser_test.go`.
- CI failure without diagnostic steps does not block further work.

## Status
In progress.
