# Increment 1524 — PLRM 3.14.1 Binary Token Encoding conformance audit

## Objective

Audit the LanguageLevel 2/3 Binary Token Encoding implementation against Adobe *PostScript Language Reference*, Third Edition, Section 3.14.1 and Table 3.25. The goal is to establish a traceable specification-to-code-to-test matrix and close only demonstrated gaps.

## Scope

- Enumerate every standard assigned token type in the PLRM range 132–146 and 149; explicitly classify reserved/unassigned values and Display PostScript extension values 147/148.
- Verify integer encodings and byte order, signed boundaries, fixed-point representation selector ranges/scales, IEEE and native real formats, boolean payload values, short/long strings, system-name index resolution, and homogeneous number arrays.
- Verify exact token source spans and payload byte consumption, including truncated headers/payloads and continuity with following ASCII tokens.
- Verify the distinction between token-level source encoding and Parser AST materialization; do not add execution semantics to Lexer/Parser.
- Map each rule to implementation symbols in lexer/binary.go and exact tests in lexer/lexer_test.go / parser/parser_test.go.
- Add focused tests only for verified gaps, in existing module test files. Do not create new test files and do not change production behavior without a PLRM-backed discrepancy.
- Do not reproduce copyrighted PLRM examples; use original byte fixtures.

## Acceptance checklist

- [x] Archive plan before audit/implementation.
- [x] Produced a PLRM §3.14.1 / Table 3.25 traceability matrix in docs/SYNTAX_SUPPORT.md.
- [x] Verified all standard assigned token types and explicit unsupported/reserved classifications.
- [x] No missing standard token production or payload test gap was found; recorded the no-code-change rationale.
- [ ] Keep Lexer tests in lexer/lexer_test.go and Parser integration tests in parser/parser_test.go.
- [ ] Run gofmt, go test ./..., 100% Lexer/Parser statement coverage, Race, all three configured Fuzz targets, go vet ./..., and upload coverage/diagnostics.
- [x] Reused CI #3821 / run 50680784590, which passed all gates on unchanged code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.

## Dependencies and constraints

- Increment 1523 completes the ASCII scanner audit against PLRM §3.2.2; its traceability matrix is in docs/SYNTAX_SUPPORT.md.
- Increment 1522 CI #3821 / run 50680784590 passed on source SHA 7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d.
- Binary Object Sequence Encoding (PLRM §3.14.2) is outside this increment and remains a separate audit target.
- Continue on main; use incremental plan/status/log updates and keep tests grouped by module.


## Audit completion
- [x] PLRM §3.14.1 and Tables 3.25–3.26 mapped to `lexer/binary.go` and exact existing Lexer/Parser test functions in `docs/SYNTAX_SUPPORT.md`.
- [x] Verified all assigned standard token types 132–146 and 149, reserved 147/148, and unassigned 150–159; no missing case identified.
- [x] No production/test change was justified. Existing tests are already grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- [x] CI #3821 / run 50680784590 passed all gates on unchanged code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- [x] Increment 1524 is COMPLETED as a specification traceability audit, not a blanket conformance claim.
