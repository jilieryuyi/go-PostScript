# Increment 1411 — Parser token-dispatch compatibility audit

Date: 2026-12-20
Branch: `main`

## Goal
Audit the boundary between Lexer token kinds and Parser object dispatch against the current PostScript grammar. Identify token kinds that are emitted by Lexer but are not intentionally handled by Parser, and distinguish structural delimiters, non-object sentinels, and valid atom/composite forms. Extend existing grouped tests only when a concrete coverage gap is proven.

## Planned work
- [x] 1411.1 Inspected lexer/lexer.go: all 20 declared Kind values from Illegal through Mark are enumerated.
- [x] 1411.2 Compared all 20 kinds with parseObject dispatch: 3 opening composites, BOS, homogeneous arrays, 3 closing delimiters, EOF, Illegal, and 10 atom kinds are all explicitly handled.
- [x] 1411.3 Confirmed delimiters/EOF/Illegal are control or error tokens rather than standalone objects; all other emitted kinds have an intentional object/composite dispatch.
- [x] 1411.4 No dispatch gap found. Existing grouped Parser tests already cover the relevant atom, composite, BOS, homogeneous-array, delimiter, EOF, and Illegal paths; no redundant test was added.
- [x] 1411.5 Verified existing regression coverage includes source spans, resolver preflight/side effects, depth boundaries, and cursor rollback.
- [ ] 1411.6 Run gofmt and review the exact diff; commit to `main` only.
- [ ] 1411.7 Inspect hosted CI execution and logs, then run/confirm full tests, Race, Lexer/Parser statement coverage, Fuzz, and Vet. Never mark unexecuted stages complete.
- [x] 1411.8 Incrementally updated this plan and repository development plan/status/log.

## Constraints
- Work on `main` only.
- Keep Lexer tests in `lexer/lexer_test.go` and Parser tests in `parser/parser_test.go`.
- Preserve the target of 100% Go statement coverage for Lexer and Parser.
- Do not change production behavior without a language-spec or reproducible compatibility defect.
- CI #3586 (run ID `50605572755`) remains queued with no runner steps/logs at plan creation; continue tracking it separately from any new commit-triggered run.


## Audit result — 2026-12-20
- Lexer declares 20 token kinds; Parser dispatch accounts for all of them.
- No production defect or missing token-dispatch test was established by this audit. No code change was justified.
- CI #3586 remains queued; hosted validation is still pending.


## Validation reconciliation — 2026-12-20
- CI #3586 did execute and provided evidence: Lexer 745/745 statements (100.0%), Parser 712/712 statements (100.0%), `go test -race ./...` passed, all three configured fuzz targets passed, and `go vet ./...` passed.
- The CI run failed only at the Go formatting gate; ordinary `go test ./...` was skipped. The exact formatting repair is tracked separately in Increment 1412.
- Audit work is complete; 1411.6 is superseded by Increment 1412's formatting remediation. Hosted CI validation is not green until Increment 1412's replacement run passes.
