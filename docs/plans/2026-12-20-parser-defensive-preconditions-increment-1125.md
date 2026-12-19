# Increment 1125 — parser composite/dictionary defensive precondition regression coverage

- **Branch:** `main`
- **Status:** planned; implementation and CI verification pending.
- **Context:** `parseComposite` and `parseDictionary` independently validate opening-token source spans and structural payloads before changing cursor/depth state. Existing direct precondition tests cover nil/empty parser, invalid dispatch arguments, unexpected token kinds, and depth limits, but omit malformed opening spans and non-nil payloads on structural opening tokens.
- [ ] Extend the existing `TestParseCompositePreconditionErrors` table in `parser/parser_test.go` with a reversed source span and an ArrayStart token carrying an invalid payload.
- [ ] Extend the existing `TestParseDictionaryPreconditionErrors` table with a reversed source span and a DictionaryStart token carrying an invalid payload.
- [ ] Assert exact error category and that cursor/depth remain unchanged for all rejected preconditions.
- [ ] Keep tests in `parser/parser_test.go`; do not add a new test file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable test access is available; never claim unexecuted checks passed.
- [ ] Recheck Increment 1124 Go CI and Runner Diagnostic jobs; record pending/queued infrastructure separately from source failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
undefined