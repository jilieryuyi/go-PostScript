# Increment 1177 — PLRM numeric and ASCII85 grammar audit

## Scope
Continue language-compatibility work while hosted Actions jobs remain queued. Audit the current numeric-token grammar and ASCII85 scanner against PLRM rules and the consolidated Lexer regression suite. Do not alter well-formed behavior or add speculative source changes.

## Completed
- [x] Confirmed `main` remains the only branch; latest baseline before this increment is `e3970417f3d257dd277178aa6bed95b8de7e2d63`.
- [x] Rechecked Go CI run `50546517568`: still Queued; job `155965810905` has no started steps, logs, or artifacts. Runner Diagnostic `50544561171` is also still Queued.
- [x] Compared decimal integer, exponent-form real, and radix-number handling with PLRM numeric grammar. The implementation accepts exponent forms such as `1E6`, `1.0E-5`, and `-.5E+3`, consistent with PLRM; existing tests cover valid and malformed forms.
- [x] Audited ASCII85 opening/closing delimiters, PostScript whitespace removal, alphabet bounds, `z` shorthand tuple placement, 32-bit tuple overflow, and partial tuple padding.
- [x] Confirmed focused cases are already grouped in `lexer/lexer_test.go`; no extra test file is needed.
- [x] No concrete compatibility defect was established by this static audit, so no lexer/parser source change was made.

## Not done / blockers
- [ ] Run full Go CI on an available hosted runner and inspect actual test, race, fuzz, vet, and coverage output.
- [ ] Use actual uncovered statements to continue the 100.0% Lexer and Parser coverage work.
- [ ] Continue PLRM grammar review only where a concrete mismatch can be demonstrated.

## Status
Static numeric and ASCII85 audit complete. CI execution remains blocked by queued runner allocation. No test pass or coverage percentage is claimed.
