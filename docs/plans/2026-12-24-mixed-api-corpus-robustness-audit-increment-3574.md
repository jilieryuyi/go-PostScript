# Increment 3574 — MIX/API, CORPUS, REFVEC and ROBUST audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Reconcile the remaining mixed-stream/API, external corpus, independent reference-vector and robustness requirements against current Lexer, Parser and VM source/tests, corpus README/manifest, and user-reported latest-main full-suite validation.

## MIX/API findings

- MIX-01: mixed ASCII, standard Binary Token and BOS transitions are exercised by Lexer and ParseSource integration tests, including consecutive binary tokens, nested ASCII composites and following ASCII roots. Native external samples are limited to the corpus inventory below.
- MIX-02: opaque payload isolation is covered by byte-domain tests for Binary Token strings, BOS character data, comments/strings, CRLF segmentation, exact spans and following-token continuity. Payload bytes are not re-lexed as token headers.
- MIX-03: resolver behavior includes default/nil/custom resolver, assigned and missing indices, repeated occurrences, byte-order equivalence, source-order traversal, callback failures/panics, typed-nil handling, snapshot isolation and side-effect-free preflight before callback invocation. Resolver remains optional by API contract.
- MIX-04: ParseSource API parity, nil-resolver equivalence, unchanged LexError identity/position, structural SyntaxError, no partial Program on failure, EOF behavior and API-parity fuzz targets are covered.
- MIX-05: file-form `token` name bytes now match Lexer semantics. Regression cases preserve literal `/A#20B` and executable `A#20B` as the exact name bytes; `#xx` is not PDF name decoding. The fix and test are in the existing VM files. User's latest-main full-suite pass is accepted as validation; no rerun.

## CORPUS findings

- CORPUS-01: two file-backed public-domain documents are present: `doretree.ps` (137,290 bytes) and `test-simple.eps` (183 bytes). README records upstream source, author/rights evidence and immutable provenance; manifest records Git blob IDs and structural parser assertions.
- CORPUS-02: `lcd_binary.ps` is a 52-byte mixed ASCII/Binary Token sample reconstructed byte-for-byte from a complete published hexdump. The README records attribution, CC BY-SA 3.0 basis and the limitation that the original downloadable asset was not independently retrieved. It is a useful native mixed-token sample, but not a broad independent corpus.
- CORPUS-03: no qualifying native external BOS-bearing LanguageLevel 2/3 PS/EPS document has been admitted. Manifest count `native_external_bos_documents` remains zero. Synthetic fixtures and generated BOS reference vectors are deliberately not counted as external documents. This requirement remains open-evidence.
- CORPUS-04: manifest regression verifies file bytes, Git blob identities, category totals, metadata and path constraints. Inline reference vectors are explicitly excluded from file-backed document counts.

## REFVEC findings

- REFVEC-01: independent PSCatLabs/pscat vectors cover 12-byte normal-header BOS integer objects in big- and little-endian forms, including tag, executable attribute, value and exact frame length.
- REFVEC-02: independent Ghostscript 10.05.1 `writeobject` vectors cover a 74-byte nested mixed-object graph in both byte orders. Assertions cover integer, literal name, string, nested boolean array and null. User-reported latest-main full-suite pass is accepted without rerun.
- Both reference-vector families are test-only vectors, not native document corpus evidence.

## ROBUST findings

- Existing deterministic tests cover malformed headers/records, invalid lengths and offsets, bounds arithmetic, truncation, parser rollback, failure atomicity, depth limits, BOS expansion budgets, resolver panic containment and state isolation.
- Lexer and Parser expose extensive fuzz targets for arbitrary bytes/tokens, framing, references, object fields, graph cycles/overlaps, API parity, depth boundaries, mixed streams and rollback.
- A normal `go test ./...` executes each fuzz target's seed corpus, not a sustained fuzz campaign. The current user-reported pass validates deterministic tests and fuzz seeds only; no time-bounded fuzz campaign or corpus-wide robustness closure is claimed.

## Matrix reconciliation

- In-scope requirement denominator is 66: ASCII 12 + Parser 11 + Binary Token 13 + BOS 18 + MIX/API 5 + CORPUS 4 + REFVEC 2 + ROBUST 1.
- Updated all 12 MIX/API, CORPUS, REFVEC and ROBUST rows in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with precise evidence and remaining limitations.
- No production change or new test file was justified by this audit.
- User reported `go test ./... -count=1 -v -timeout 300s` passed on latest main. Accepted without rerunning; CI ignored.

## Open items

1. CORPUS-03/BOS-10: obtain and admit a provenance-/license-reviewed native external BOS-bearing PS/EPS document.
2. CORPUS-02: seek further independently sourced mixed Binary Token samples; current fixture is a reconstruction from published hexdump.
3. ROBUST-01: define and run a reproducible time-bounded fuzz campaign with recorded duration, corpus/seeds and findings; ordinary unit-test pass is not equivalent.
4. Continue a complete normative clause-level review of the 66-row denominator. The matrix's current named test references and static audit status do not by themselves prove every PLRM clause has exhaustive behavioral evidence.

## Result

- MIX-01..05, CORPUS-01/02/04 and REFVEC-01/02: verified for the bounded evidence stated above.
- CORPUS-03: open-evidence.
- ROBUST-01: baseline covered; final fuzz campaign remains open.
- No production defect demonstrated in this increment.
- Overall LanguageLevel 3 parsing 100% conformance is not yet achieved or claimed.

## Next

Perform Increment 3575: full 66-row matrix denominator and test-reference reconciliation, check for stale or contradictory status statements across `DEVELOPMENT_PLAN.md`, matrix and archive records, and produce a finite remaining-gap checklist with explicit closure criteria.