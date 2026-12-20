# Increment 1411 — Parser token-dispatch compatibility audit

Date: 2026-12-20
Branch: `main`

## Goal
Audit the boundary between Lexer token kinds and Parser object dispatch against the current PostScript grammar. Identify token kinds that are emitted by Lexer but are not intentionally handled by Parser, and distinguish structural delimiters, non-object sentinels, and valid atom/composite forms. Extend existing grouped tests only when a concrete coverage gap is proven.

## Planned work
- [ ] 1411.1 Inspect the authoritative Lexer token-kind declarations and enumerate every emitted token kind.
- [ ] 1411.2 Compare the complete token-kind set with `Parser.parseObject`, structural token validation, and parser token-stream preflight.
- [ ] 1411.3 Trace each uncovered or ambiguous kind to its lexer production and PostScript language role; do not assume every token kind is a standalone object.
- [ ] 1411.4 Add or refine focused table-driven tests in the existing `parser/parser_test.go` only for demonstrated gaps; avoid new test files.
- [ ] 1411.5 Preserve source-position, resolver-side-effect, depth, and failure-cursor guarantees in regression coverage.
- [ ] 1411.6 Run gofmt and review the exact diff; commit to `main` only.
- [ ] 1411.7 Inspect hosted CI execution and logs, then run/confirm full tests, Race, Lexer/Parser statement coverage, Fuzz, and Vet. Never mark unexecuted stages complete.
- [ ] 1411.8 Incrementally update this plan and repository development plan/status/log.

## Constraints
- Work on `main` only.
- Keep Lexer tests in `lexer/lexer_test.go` and Parser tests in `parser/parser_test.go`.
- Preserve the target of 100% Go statement coverage for Lexer and Parser.
- Do not change production behavior without a language-spec or reproducible compatibility defect.
- CI #3586 (run ID `50605572755`) remains queued with no runner steps/logs at plan creation; continue tracking it separately from any new commit-triggered run.
