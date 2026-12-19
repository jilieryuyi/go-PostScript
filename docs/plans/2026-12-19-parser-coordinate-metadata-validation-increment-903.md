# Increment 903 — Parser source-coordinate metadata validation

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The parser validates byte offsets and byte-span ordering, but does not validate optional one-based line/column metadata or its progression across positioned tokens. Lexer-produced positions use positive one-based line and column values. Externally constructed synthetic tokens may leave both fields zero.

## Scope
- Validate line/column metadata only when supplied; `(Line, Column) == (0, 0)` remains unspecified.
- Reject partially supplied or negative/non-positive coordinate pairs.
- Reject token end coordinates preceding token start coordinates.
- Reject coordinate regression between adjacent tokens when both boundary positions provide coordinates.
- Preserve byte-offset-only synthetic token compatibility.
- Add grouped parser regressions for valid multiline progress, coordinate rollback, partial metadata, and synthetic metadata.

## Acceptance
- [x] Plan archived before implementation.
- [x] Coordinate metadata validity enforced without requiring metadata on synthetic tokens.
- [x] Token-local and cross-token coordinate progression validated.
- [x] Byte-offset-only and all-zero synthetic streams remain accepted.
- [ ] Tests remain grouped in `parser/parser_test.go`.
- [x] CI outcome recorded: Go CI run `50480498885` and Runner Diagnostic run `50480498872` failed with `steps=null`; no test execution logs were exposed.

## Completion
- Production implementation: **completed**.
- Regression source: **completed**.
- Runtime validation: pending.
