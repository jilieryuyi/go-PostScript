# Increment 1526 — PLRM parser structure and syntax/semantics boundary audit

## Objective

Audit the structural Parser against PLRM Third Edition §3.2.2 (pp. 32–33), §3.3 object attributes, and the relevant name semantics in §3.12.2. Confirm that the AST represents scanner-created structures faithfully while leaving execution-time validation to the future VM.

## Scope

- Audit top-level scanned object sequences and empty input behavior.
- Audit array construction tokens `[ ]`, procedure scanning `{ }`, and LanguageLevel 2 dictionary construction tokens `<< >>`.
- Verify literal/executable distinctions for executable names, literal names, immediately evaluated names, procedures, arrays, and dictionaries.
- Verify nested and empty composites, source spans, EOF and delimiter mismatch errors, invalid token kinds, and configured depth limits.
- Audit dictionary key/value parity and key-type validation boundaries: these are execution/operator semantics, not structural Parser errors unless PLRM explicitly requires otherwise.
- Audit BOS-derived array objects and homogeneous number arrays as binary scanner output materialized into AST nodes; preserve source token metadata and graph safety limits.
- Map each rule to parser implementation and exact tests in `parser/parser_test.go`; add only specification-backed missing tests to that same file.
- Do not implement VM execution or dictionary/operator semantics in the Parser.

## Acceptance checklist

- [x] Archive plan before audit/implementation.
- [ ] Add a PLRM-to-Parser-to-test traceability matrix to docs/SYNTAX_SUPPORT.md.
- [ ] Classify all reviewed behaviors as structural syntax, scanner object attributes, runtime semantics, or implementation safety limits.
- [ ] Add tests only for proven missing Parser cases; otherwise record no-code-change rationale.
- [ ] Keep all Parser tests in parser/parser_test.go; no new test file.
- [ ] Run gofmt, go test ./..., 100% Lexer/Parser statement coverage, Race, all three configured Fuzz targets, go vet ./..., and upload coverage/diagnostics.
- [ ] Accept only after hosted CI passes on the exact final source SHA.

## Dependencies and constraints

- Increment 1525 completes the PLRM §3.14.2 Binary Object Sequence traceability audit.
- Current verified code SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d` passed CI #3821 / run 50680784590.
- Continue on `main`; keep Parser tests consolidated; preserve the rule that parser structure must not execute operators or validate runtime stack semantics.
