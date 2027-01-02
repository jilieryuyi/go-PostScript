# Increment 3573 — BOS-01..BOS-18 assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Static assertion audit of the 18 BOS requirements against PLRM §3.14.2–§3.14.3, the BOS format tables, `lexer/binary.go`, consolidated Lexer/Parser tests and VM execution-context tests. No production change or duplicate test was justified by this pass.

## Findings

- BOS-01: all four token variants (big/little byte order × IEEE/native real) are exercised for header/record decoding and nested arrays. Native real is read using host-native byte order; standard real variants use the token's declared byte order.
- BOS-02: normal four-byte and extended eight-byte headers are tested. Header length/count limits, staged extended-header truncation, minimum total size, declared-payload bounds, and following-token cursor boundaries are covered.
- BOS-03/BOS-13: the full 7-bit object type domain (0–127), both executable-bit states and all four encodings are tested. Assigned types 0–6, 9 and 10 are accepted; all other low-seven-bit codes reject.
- BOS-04: integer and real raw value byte-lane vectors run across all four variants. Signed extrema, IEEE special values and native-real format are covered. The entire 32-bit numeric value domain is not exhaustively enumerated.
- BOS-05: string, name and immediately-evaluated-name character-data offsets have four-encoding byte-lane/boundary coverage. Exact-end, out-of-range, shared and overlapping character data are checked. The complete uint32 offset domain is sampled by lane and boundary vectors, not enumerated.
- BOS-06: array offsets must be 8-byte aligned and ranges must remain within the object-record region. Lexer tests preserve references as descriptors and cover shared/cyclic graphs; Parser tests materialize shared, mutual and recursive array references.
- BOS-07: empty string and empty array ignore their value fields, including deliberately invalid-looking offsets; non-empty values are range checked.
- BOS-08/BOS-12: first top-level record tag is preserved for all 256 byte values across four variants. Parser retains tag metadata. All subsidiary record tag bytes must be zero.
- BOS-09: truncated payload and malformed-record recovery are exercised across all four variants. Decode failures leave the payload cursor unchanged; successful decoding consumes exactly one sequence and preserves following-token continuity.
- BOS-10: synthetic mixed ASCII/Binary transitions, introducer/name boundaries, binary bytes inside strings/comments, BOS nested in ASCII composites, and BOS sharing/cycles are covered. No admitted native external BOS-bearing PS/EPS document corpus exists yet; this row remains open-evidence.
- BOS-11: Table 3.27 unused-field rules are enforced: null/mark fields zero; integer length zero; real scale range; name length/sentinel constraints; boolean length/value; string and array range rules. First top-level tag is the explicit exception; subsidiary tag bytes remain zero.
- BOS-14: all 65,536 raw scale-field values across all four variants are tested: 0 selects IEEE/native binary32, 1–31 selects signed 32-bit fixed-point scale, and 32–65535 reject.
- BOS-15: all 65,536 unsigned string-length values across all four variants are tested; zero-length strings ignore offset, non-empty lengths require in-bounds character data.
- BOS-16: all 65,536 signed name-length bit patterns across all four variants distinguish positive character-data lengths, -1 system-name sentinel, and reserved zero/negative values.
- BOS-17/BOS-18: immediately-evaluated names use the signed 16-bit length rules. The full 65,536-value domain is exercised across all four variants; system-name sentinel semantics remain non-literal independent of the executable attribute.

## Implementation boundaries

- Header parsing chooses endian from token type and native-real mode independently. Extended header is selected by zero normal-header top-count, then uses 16-bit top-count and 32-bit total size.
- Every 8-byte record is decoded, including subsidiary records; the record area ends at the earliest non-empty name/string payload offset.
- Array references are byte offsets expressed in 8-byte record units. Alignment and bounds are checked before Parser graph materialization.
- The first record's second byte is sequence tag metadata; subsidiary records' corresponding byte is an unused field and must be zero.
- Lexer/Parser preserve BOS object graph and metadata. VM execution context determines immediate/deferred execution; the parser itself does not execute BOS contents. `token` file-operator behavior is separately covered by VM tests.

## Remaining evidence limits

1. BOS-10 remains open until a provenance- and license-reviewed native external PS/EPS document containing BOS is admitted and tested.
2. BOS-04/05 raw 32-bit value/offset domains use byte-lane and boundary vectors rather than full 2^32 enumeration.
3. Synthetic BOS vectors and cross-implementation reference vectors are not substitutes for a native document corpus.

## Result

- BOS-01..BOS-09 and BOS-11..BOS-18: assertion-level audit complete for current requirement rows; no demonstrated implementation defect.
- BOS-10: open-evidence only; no synthetic-test promotion to external-corpus closure.
- Updated `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with per-row audit scope and evidence boundaries.
- Reused existing `lexer/lexer_test.go`, `parser/parser_test.go` and `vm/vm_test.go`; no new test file or production change.
- User reported latest-main `go test ./... -count=1 -v -timeout 300s` passed; accepted without rerunning. CI ignored.
- Overall LanguageLevel 3 parsing conformance is not yet 100%; external corpus and remaining matrix-wide final normative review remain.

## Next

Audit the mixed/API and corpus/reference-vector requirements (MIX/API, CORPUS, REFVEC, ROBUST) and then perform a complete matrix denominator/scope reconciliation, explicitly listing every remaining open-evidence requirement.