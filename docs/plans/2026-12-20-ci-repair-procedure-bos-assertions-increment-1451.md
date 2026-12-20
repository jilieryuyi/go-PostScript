# Increment 1451 — Repair procedure BOS regression CI compile errors

Date: 2026-12-20
Branch: `main`

## Goal
Repair the compile errors introduced by Increment 1450's grouped Parser regression, then validate the exact final source revision through all required hosted CI gates.

## Planned work
- [x] Inspect CI #3646 logs and identify the exact compile failures.
- [x] Confirm the Lexer token-kind type is `lexer.Kind`, not `lexer.TokenKind`.
- [x] Confirm Parser AST child collections store `Node` values, not `*Node` pointers.
- [ ] Correct only the assertion helper signature and keep all related coverage in `parser/parser_test.go`.
- [ ] Run hosted CI on the correction commit.
- [ ] Repair any further evidenced failures and repeat validation.
- [ ] Update development plan/status/log and close only after all required gates pass.

## Constraints
- Work directly on `main`; do not create a feature branch.
- Do not add test files; keep Parser tests grouped in `parser/parser_test.go`.
- Avoid production changes unless a test demonstrates a production defect.
- CI failures do not block continued development, but every failure must be diagnosed and repaired.
- Do not claim local execution; use hosted CI evidence.

## Acceptance
- Test package compiles.
- gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet pass on the final source SHA.

## Implementation progress
- [x] Replaced nonexistent `lexer.TokenKind` with exported `lexer.Kind`.
- [x] Changed assertion helper input from `*Node` to `Node`, matching Parser AST child storage.
- [x] Kept the fix in existing `parser/parser_test.go`; no new test file and no production change.
- Source commit: `b3d84cd314c72194eed5dcbbfd873414fc74acd7`.
- [ ] Hosted CI validation pending.

## Final validation closure
- [x] CI #3647 (run `50638423174`) passed on correction source SHA `b3d84cd314c72194eed5dcbbfd873414fc74acd7`.
- [x] gofmt, full tests, Lexer/Parser 100.0% statement coverage and gate, Race, all three Fuzz targets, Vet, diagnostics upload, and job completion passed.
- [x] Increment 1451 is closed.
- CI run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50638423174
