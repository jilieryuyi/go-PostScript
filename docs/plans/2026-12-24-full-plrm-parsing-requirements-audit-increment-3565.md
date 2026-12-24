# Increment 3565 — Full PLRM parsing-requirements matrix closure audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Target branch: main

## Objective

Establish a finite, auditable definition of 100% PostScript language parsing coverage by reconciling every in-scope PLRM requirement with implementation and direct test evidence.

## Audit procedure

1. Enumerate every row in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`; preserve stable requirement IDs.
2. Link each requirement to the exact PLRM chapter/section/table and relevant implementation entry points.
3. Link each requirement to concrete tests and verify that assertions test the stated behavior rather than merely execute a code path.
4. Classify scope explicitly: lexical decoding, token boundaries, syntax/structural parsing, object metadata/attributes, source positions, error/recovery behavior, and supported binary encodings are in scope; execution semantics, VM resource behavior, graphics, fonts, filters, device behavior, and rendering are separate runtime/conformance scope unless needed to interpret syntax.
5. Identify stale test names, indirect-only assertions, untracked PLRM clauses, implementation-defined behavior, reserved codes, and evidence gaps.
6. Produce a finite P7/P8 checklist with exact tests or documentation required to close each remaining row.

## Existing known open evidence

- BOS-10: mixed BOS/ASCII/binary stream evidence is synthetic-only; native external BOS corpus remains absent.
- CORPUS-03: no native external BOS-bearing LanguageLevel 2/3 PS/EPS document with verifiable bytes, provenance, and redistribution license has been admitted.

## Acceptance criteria

- Every in-scope PLRM parsing requirement has a stable ID, precise normative reference, implementation mapping, and direct test evidence.
- Out-of-scope runtime semantics are explicitly classified rather than silently counted as parser coverage.
- No row is marked closed solely because a related test exists; assertions must establish the specified behavior.
- Remaining open items are finite, independently actionable, and linked to a test or evidence artifact.
- Overall 100% parsing coverage is not claimed while any in-scope requirement remains open or evidence is indirect.

## Constraints

- Work directly on `main`.
- Prefer existing module test files; avoid creating many small files.
- User-reported local full-suite feedback is the validation authority; do not rerun a suite already reported passing.
- Ignore CI results.

## Increment 3565 audit update

- [x] Recount stable requirement IDs: 65 in-scope rows (ASCII 12, Parser 11, Binary Token 13, BOS 18, mixed/API 4, corpus 4, reference vectors 2, robustness 1); corrected the former 62-row statement.
- [x] Compared all 115 unique named test references with current Lexer/Parser/VM test declarations; zero missing declarations.
- [x] Reconciled stale validation-pending notes from the latest user-reported full-suite pass; no duplicate test run.
- [ ] Continue assertion-level review; a declared test function is not by itself proof that each linked normative clause is asserted.

## Status

IN PROGRESS — inventory arithmetic and test-symbol integrity verified; assertion-level normative review remains.
