# Increment 1523 — PLRM 3.2.2 ASCII scanner conformance audit

## Objective

Reconcile the current ASCII scanner implementation and consolidated lexer tests against Adobe *PostScript Language Reference*, Third Edition, Section 3.2.2 (pp. 26–33). The project explicitly requires specification-based lexical coverage; 100% Go statement coverage alone is not a language-conformance claim.

## Scope

- Audit scanner whitespace and newline rules against PLRM Table 3.1: NUL, HT, LF, FF, CR, SP; CRLF is one newline.
- Audit all ten delimiters and the regular-character rule, including non-ASCII/high-byte behavior and the 128–159 binary-token introducer exception used by the mixed scanner.
- Audit comments: percent through CR, LF, CRLF, or FF; comments act as one whitespace separator.
- Audit integer, real, and radix number productions, including implementation-range behavior and malformed numeric lookalikes.
- Audit literal text strings: balanced parentheses, all defined escapes, ignored unknown escapes, CR/LF/CRLF continuation, raw newline normalization, one-to-three octal digits and high-order overflow.
- Audit hexadecimal strings: allowed digits, whitespace, odd nibble, invalid bytes, and unterminated input.
- Audit ASCII85 strings as LanguageLevel 2+: delimiter, tuple/trailing-group rules, shorthand, whitespace, and malformed input.
- Audit literal, executable, and immediately evaluated names plus empty-name and delimiter boundaries.
- Audit array, procedure, and dictionary delimiters and their distinction between parser structure and execution semantics.
- For every requirement, record PLRM section/page, implementation location, and exact existing test name(s). Add only genuinely missing tests to `lexer/lexer_test.go`; do not split the module's tests into new files.
- Do not copy text or sample programs from the copyrighted reference. Use short original inputs in tests.

## Acceptance checklist

- [x] Archive this plan before implementation/audit.
- [x] Produced a traceable PLRM-to-code-to-test audit table in `docs/SYNTAX_SUPPORT.md`.
- [x] Verified each in-scope rule against implementation and existing tests; classified as covered or implementation-specific.
- [x] No missing lexical production was found; recorded the no-code-change rationale. Existing regression tests already cover the audited rules.
- [x] Confirmed Lexer regressions remain consolidated in `lexer/lexer_test.go`; no additional test file.
- [x] Reused the successful CI #3821 run on unchanged source SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`: gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, and artifacts all passed.
- [ ] Accept only after hosted CI passes on the exact final source SHA.

## Constraints and dependencies

- Increment 1522 completed after CI #3821 / run 50680784590 passed on source SHA `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- PLRM Section 3.2.2 is the normative audit baseline; binary encodings remain covered by the separate Section 3.14 workstream.
- Go statement coverage and fuzz smoke runs are evidence for implementation quality, not proof of complete PostScript syntax conformance.
- Continue on `main`; consolidate tests by module; record plan/status/log changes incrementally.


## Audit completion
- [x] PLRM §3.2.2 pp. 26–33 mapped to scanner implementation and exact existing tests in `docs/SYNTAX_SUPPORT.md`.
- [x] No confirmed implementation gap or missing lexical test was found in the audited scope; no code change was justified.
- [x] Current code SHA remains `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`; CI #3821 / run 50680784590 passed every configured gate on this exact code SHA.
- [x] Increment 1523 is COMPLETED as a specification traceability audit (not a claim that all PostScript syntax is conformant).
