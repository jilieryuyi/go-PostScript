# Increment 1379 — Homogeneous Number Array literal-attribute regression

Date: 2026-12-20
Branch: `main`
Normative reference: Adobe *PostScript Language Reference*, Third Edition, §3.14, "Homogeneous Number Arrays" (printed page 161): Token 149 represents a literal array object.

## Finding

The Parser currently materializes `lexer.HomogeneousNumberArray` as an `ArrayNode` without setting `Node.Executable`; the zero value is correctly false. The existing basic source-to-AST test checks the array kind and element values but does not assert this normative literal attribute. Add the missing assertion to that existing test so the PLRM rule cannot regress.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1379.1 | Verify PLRM Token 149 literal-array requirement against current parser behavior | [x] Complete — PLRM §3.14 says the scanner produces a literal array object; current node defaults to non-executable |
| 1379.2 | Identify existing consolidated source-to-AST regression test | [x] Complete — `TestParseBinaryBooleanAndHomogeneousArray` in `parser/parser_test.go` |
| 1379.3 | Add explicit non-executable assertion to the existing test; no new test file | [ ] Pending |
| 1379.4 | Run Parser tests and full CI for the exact resulting source commit; inspect test, gofmt, 100% coverage, Race, Fuzz and Vet outcomes | [ ] Pending |
| 1379.5 | Update syntax support and cumulative development plan/status/log with source commit and validation state | [ ] Pending |

## Guardrails

- Commit directly to `main`; no feature branch.
- Keep Parser tests consolidated in `parser/parser_test.go`.
- Do not change runtime behavior: current implementation already follows the literal-array rule.
- CI #3539 for the earlier ASCII85 source commit is still queued. The new source commit will supersede that same-ref run under the workflow's `cancel-in-progress: true` policy; validate the newer source SHA instead.
- Never claim a test or coverage gate passed until the corresponding run executes and completes successfully.
