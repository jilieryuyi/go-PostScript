# Increment 900 — Zero-width EOF token validation

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The lexer emits EOF as a zero-width position marker (`Start == End`). The parser currently validates EOF payload and terminal placement, but accepts externally constructed EOF tokens with a non-zero source span.

## Scope
- Validate that EOF has identical Start and End positions before consuming it.
- Preserve existing acceptance of synthetic EOF tokens whose positions are both zero-valued.
- Add malformed-span, valid-zero-width, and terminal-order regression coverage in `parser/parser_test.go`.
- Keep parser state/cache assertions and avoid a new test file.

## Acceptance
- [x] Plan archived before implementation.
- [x] Non-zero EOF span returns a positioned SyntaxError before consuming EOF; regression asserts cursor/depth preservation and cached error identity.
- [x] Zero-width EOF accepted for explicit source positions and zero-valued synthetic positions.
- [x] Duplicate EOF rejected by terminal-token rule; first EOF alone is consumed.
- [ ] gofmt and focused/full/race tests run when Go runtime is available.
- [x] CI outcome recorded: Go CI run `50479821990` and Runner Diagnostic run `50479822073` failed with `steps=null`; no test output was exposed. This does not block development.

## Completion
- Production implementation: **completed**.
- Regression source: **completed**.
- Runtime validation: pending; no test-pass claim until actually executed.
