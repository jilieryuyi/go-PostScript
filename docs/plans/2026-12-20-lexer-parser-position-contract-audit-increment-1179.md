# Increment 1179 — Lexer/Parser source-position contract audit

## Scope
Audit the integration contract between Lexer token source spans and Parser diagnostics/preflight validation. Focus on byte offsets, one-based line/column coordinates, UTF-8 byte-oriented columns, mixed newline sequences, opaque binary payload boundaries, synthetic tokens, EOF framing, and error-position propagation.

## Completed
- [x] Reconfirmed the sole development branch is `main`; baseline HEAD is `4f5770eabd95d7d810b36b47a42d787ec2690cd1`.
- [x] Rechecked current Actions runs: Go CI `50546517568` remains Queued with job `155965810905` unstarted; older Go CI `50545815023` remains Pending; Runner Diagnostic `50544561171` remains Queued. No execution logs, steps, or artifacts are available.
- [x] Audited Lexer position advancement and token span creation, including byte-oriented columns, CR/LF/CRLF accounting, and opaque binary payload boundaries.
- [x] Audited Parser source-order preflight, zero-width EOF requirements, monotonic offsets/coordinates, synthetic zero-position tokens, and diagnostic position propagation.
- [x] Cross-checked existing consolidated tests in `lexer/lexer_test.go` and `parser/parser_test.go`, including UTF-8 positions, mixed line endings, CRLF split across binary payload boundaries, zero-width token boundaries, EOF framing, and nested diagnostic positions.
- [x] No concrete integration defect was established by static inspection; no speculative source patch or additional test file was created.
- [x] Preserved module test grouping.

## Not done / blockers
- [ ] Execute full Go CI, Race, Fuzz, Vet, and coverage checks when a hosted runner becomes available.
- [ ] Use measured uncovered statements to continue Lexer and Parser 100.0% coverage work.
- [ ] Continue compatibility work against a concrete reproducible discrepancy.

## Status
Static Lexer/Parser source-position integration audit complete. Hosted Actions remains queued; no runtime test pass or coverage percentage is claimed.
