# Increment 1125 — parser composite/dictionary defensive precondition regression coverage

- **Branch:** `main`
- **Status:** regression committed; CI and executable test verification pending.
- **Context:** `parseComposite` and `parseDictionary` independently validate opening-token source spans and structural payloads before changing cursor/depth state. Existing direct precondition tests cover nil/empty parser, invalid dispatch arguments, unexpected token kinds, and depth limits, but omit malformed opening spans and non-nil payloads on structural opening tokens.
- [x] Extend the existing `TestParseCompositePreconditionErrors` table in `parser/parser_test.go` with a reversed source span and an ArrayStart token carrying an invalid payload.
- [x] Extend the existing `TestParseDictionaryPreconditionErrors` table with a reversed source span and a DictionaryStart token carrying an invalid payload.
- [x] Assert exact error category and that cursor/depth remain unchanged for all rejected preconditions.
- [x] Keep tests in `parser/parser_test.go`; do not add a new test file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable test access is available; never claim unexecuted checks passed.
- [ ] Recheck Increment 1124 Go CI and Runner Diagnostic jobs; record pending/queued infrastructure separately from source failures.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
undefined
- **Test commit:** `9ce533f78c00892c949827762eafa9be2295d1d5`.
- **CI status:** Increment 1124 Go CI remains pending with no jobs; Runner Diagnostic remains queued. No source failure is reported, and no test pass is claimed.

- **Increment 1125 CI:** Go CI run `50534810269` is pending with no jobs yet; Runner Diagnostic run `50534810200` is queued. No CI failure is currently visible.
- **Local execution limitation:** attempting to clone the public repository for gofmt and Go tests failed because the execution environment could not resolve `github.com`; tests remain unexecuted.
