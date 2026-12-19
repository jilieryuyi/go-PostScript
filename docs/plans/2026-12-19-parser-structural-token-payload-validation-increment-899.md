# Increment 899 — Structural token payload validation

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The lexer emits EOF and all structural delimiters (array, procedure, dictionary open/close) with nil Value. Parser currently validates atom payloads but accepts externally constructed structural tokens with non-nil payloads, silently retaining malformed opening tokens or accepting malformed EOF/closing tokens.

## Scope
- Add one small validator for structural tokens whose Value must be nil.
- Apply it before EOF acceptance, on composite/dictionary openers, and before processing structural tokens inside or outside composites.
- Add table-driven regression coverage for all seven structural kinds in the existing `parser/parser_test.go`.
- Preserve parser cursor/depth rollback and cached error behavior.
- No new test file.

## Acceptance
- [x] Plan archived before implementation.
- [x] Non-nil payloads on EOF, ArrayStart/End, ProcedureStart/End, DictionaryStart/End return positioned SyntaxError.
- [x] Added a positive parse regression for nil-payload array, procedure, and dictionary delimiters.
- [x] Asserted cursor/depth rollback and cached error identity for all seven malformed structural token kinds.
- [ ] gofmt, focused/full Go tests and race tests run when Go runtime is available.
- [x] CI result recorded: Go CI run `50479631763` and Runner Diagnostic run `50479631777` failed with `steps=null`; no test output was exposed. This does not block development.

## Completion
- Production implementation: **completed**.
- Regression source: **completed**.
- Runtime validation: pending; no test-pass claim until actually executed.
