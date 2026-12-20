# Increment 1253 — Lexer system-name resolver callback contract

Date: 2026-12-20
Branch: `main`

## Audit finding
Both direct binary system-name tokens (145/146) and BOS name records (types 3/6 with system-name references) invoke caller-supplied `SystemNameResolver.ResolveSystemName` without panic containment. A resolver panic escapes `Lexer.Next` as a process-level panic, despite the lexer API otherwise reporting malformed token input as `*LexError`. The parser's separate resolver path already converts callback panics into errors, so the two public resolution paths are inconsistent.

## Tasks
- [x] Archive this plan before implementation.
- [ ] Add one internal safe resolver adapter that converts callback panics into a descriptive error without exposing panic values.
- [ ] Use it for direct binary system-name tokens and BOS system-name object references.
- [ ] Preserve resolver miss behavior, successful empty names, per-object invocation, and source cursor recovery.
- [ ] Add focused table-driven regression tests to existing `lexer/lexer_test.go`; do not add a new test file.
- [ ] Run gofmt, lexer/parser focused tests, full tests, race/fuzz/vet where possible; accurately record unavailable checks.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this archive incrementally.
- [ ] Inspect Actions and combined status for implementation and final documentation commits.

## Validation status
Not yet run. No test success is claimed before execution.
