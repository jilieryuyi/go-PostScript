# Increment 3575 — 66-row denominator and traceability reconciliation

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Denominator

Recounted stable in-scope requirement IDs in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`:

- ASCII: 12
- Parser: 11
- Standard Binary Token: 13
- BOS: 18
- MIX/API: 5
- CORPUS: 4
- REFVEC: 2
- ROBUST: 1
- Total: 66 unique IDs; no duplicate IDs.

## Test-reference reconciliation

- Current matrix contains 144 unique named `Test...` / `Fuzz...` references in 189 reference occurrences.
- All 144 names resolve to declared functions in the consolidated `lexer/lexer_test.go`, `parser/parser_test.go` or `vm/vm_test.go`; zero missing declarations.
- The three inspected test files declare 2,359 Test/Fuzz functions in total. This is inventory metadata only, not a coverage percentage.
- A declared test function does not prove every normative clause in its row. The prior increments' assertion-level audits remain necessary; this reconciliation verifies references, not test quality or PLRM completeness.

## Status reconciliation

Current row status distribution after promoting the already-audited ASCII-07 and ASCII-10 evidence from legacy `tested` labels:

- 58 assertion-audited (including the explicitly synthetic-scope BT-10/PARSE-11 rows)
- 4 verified (CORPUS-01/02, REFVEC-01/02)
- 1 implemented and assertion-audited (MIX-05)
- 1 baseline assertion-audited (ROBUST-01)
- 2 open-evidence (BOS-10 and CORPUS-03)
- 0 conformant rows

The matrix deliberately reserves `conformant` for final normative closure; none of the rows is promoted merely because a test exists or the full suite passes.

## Corrections

- ASCII-07 status was stale (`tested; retain`) despite the prior literal-string byte-domain, escape, octal, nesting, continuation and source-position evidence. It now records assertion-audited scope.
- ASCII-10 status was stale (`tested; retain`) despite Increment 3566's PLRM §3.2.2 correction and name-byte tests. It now records assertion-audited scope, including that `#xx` is not PDF name decoding.
- Matrix denominator and category totals are consistent at 66 after MIX-05 was added.

## Finite remaining-gap checklist and closure criteria

1. **BOS-10 / CORPUS-03 — native external BOS corpus (blocking evidence gap).** Close only after adding at least one independently authored, native PS/EPS document containing BOS token types 128–131, with original bytes, immutable source/provenance, redistribution license, cryptographic/Git blob hashes, and structural parser assertions in the manifest. A synthetic fixture or generated reference vector does not qualify.
2. **ROBUST-01 — sustained fuzz campaign (validation gap).** Define reproducible Go fuzz commands and time budgets for Lexer, Parser and BOS targets; run them against the latest main revision; record Go version, target names, duration, corpus/seed state, crashes and minimized regressions. Unit-test seed execution alone does not close this item.
3. **CORPUS-02 — broader native mixed Binary Token corpus (quality gap).** Seek additional independently sourced documents with original bytes and rights evidence. Current `lcd_binary.ps` is reconstructed from a published complete hexdump and its original downloadable file was not independently retrieved; keep this limitation explicit.
4. **BT/BOS numeric payload domains (scope limitation, not a demonstrated defect).** Preserve honest distinctions between exhaustive byte/selector/16-bit field domains and sampled/boundary coverage for 32-bit numeric values, IEEE patterns and 32-bit offsets. Do not claim full payload-domain enumeration unless a feasible exhaustive strategy or stronger independent proof is supplied.
5. **Final normative PLRM closure (global gate).** For every one of the 66 IDs, map the exact PLRM section/table/footnote clauses, accepted and rejected forms, implementation branch, positive/negative assertions, diagnostics/positions, and applicable corpus evidence. Resolve documented deviations and explicitly mark any truly inapplicable/excluded clause. Only then may a row be promoted to `conformant`.

## Result

- 66 unique in-scope rows; 144 unique named test/fuzz references; zero missing declarations.
- No test files or production code changed.
- Matrix updated for ASCII-07/10 legacy status; all other open-evidence and baseline limitations retained.
- User-reported latest-main `go test ./... -count=1 -v -timeout 300s` pass is accepted; no rerun. CI ignored.
- Overall LanguageLevel 3 parsing conformance is not yet 100%; current matrix has zero `conformant` rows by design.

## Next

Start Increment 3576 with the highest-priority evidence blocker: continue a provenance-/license-aware search for a native external BOS-bearing PS/EPS document, while defining the reproducible ROBUST fuzz campaign. Do not fabricate corpus evidence if no qualifying source is found.