# Increment 1064 — Encoded system-name resolver index fixture

## Objective
Correct the stale `TestLexEncodedSystemNamesWithResolver` fixture identified in Go CI #3155. The executable encoded-name token uses the following byte as its system-name index; the test expects `currentfile` (index 1) but currently supplies index 0 (`add`).

## Scope
- Update only the executable-name fixture in the existing `lexer/lexer_test.go`.
- Keep the literal-name case at index 0 and set the executable-name case to index 1.
- No production change and no new test file.

## Acceptance criteria
- [ ] Literal encoded name resolves index 0 to `add`.
- [ ] Executable encoded name resolves index 1 to `currentfile`.
- [ ] Focused and full Lexer tests pass on CI; other failures remain open.
- [ ] Incrementally update plan, status, and log.
