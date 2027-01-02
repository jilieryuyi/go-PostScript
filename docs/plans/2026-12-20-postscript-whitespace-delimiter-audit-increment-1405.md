# Increment 1405 — PostScript whitespace, comment and delimiter audit

Date: 2026-12-20
Branch: `main`

## Goal
Audit the byte-level whitespace and delimiter rules in PLRM Third Edition §3.2, with emphasis on comment termination, CR/LF/CRLF position accounting, and ASCII name boundaries.

## Work plan
- [x] 1405.1 Recheck CI run 50602921882 and identify the exact SHA it validates.
- [x] 1405.2 Inspect the six PostScript whitespace bytes: NUL, HT, LF, FF, CR and SPACE.
- [x] 1405.3 Inspect comment termination at CR, LF, CRLF, FF and EOF.
- [x] 1405.4 Inspect source position and byte-offset invariants for CR/LF/CRLF, including string and opaque binary payload paths.
- [x] 1405.5 Inspect non-whitespace near-misses (VT, DEL, A0) and high-byte name preservation.
- [x] 1405.6 Inspect the ten ASCII PostScript delimiters: `()<>[]{}/%` and their scanner dispatch.
- [x] 1405.7 Compare existing coverage before adding tests; avoid duplicate test cases and keep Lexer tests in `lexer/lexer_test.go`.
- [x] 1405.8 Record findings and the next bounded test increment.
- [x] 1405.9 Update development plan/status/log.
- [ ] 1405.10 Wait for a CI run that actually starts; inspect its executed steps and final result.

## Findings
- The six whitespace bytes are represented by `isWhite`; existing tests cover each as a token separator.
- Vertical Tab, DEL and A0 are explicitly tested as non-whitespace. The high-byte name test covers the full A0..FF range, and the binary introducer range is separately exercised.
- Comments stop at CR, LF, CRLF and Form Feed; tests cover all four endings, EOF comments, token separation and Form Feed resumption.
- Position tests cover standalone CR/LF/CRLF, comment terminators, string line endings/continuations, UTF-8 byte offsets, and opaque binary payload CRLF boundaries.
- Scanner dispatch and `isDelimiterOrSpace` include all ten PostScript delimiters. Existing tests exercise many but do not provide a single systematic matrix proving that each delimiter terminates a preceding literal name. This is a focused test gap, not a demonstrated production bug.

## Source changes
No source changes in this audit increment. Avoid triggering another source CI run while the current source-validation job is queued. Add the systematic ten-delimiter name-boundary matrix in the next source increment, in the existing `lexer/lexer_test.go`.

## CI state
- Run: https://github.com/jilieryuyi/go-PostScript/actions/runs/50602921882
- Target SHA: `2ea47bafccec79b4423eef27e87cdbf0b51ecd74`, which contains the functional lexer and test changes from Increment 1404.
- Current main HEAD at audit time: `34b63031d8ea3309a8e62e77cd7f42f507c11084`; changes after the CI target are documentation and a clarifying source comment only.
- Latest observed state: pending; job `156141987828` queued, with no executed steps. No CI pass or local test pass is claimed.

## Next increment
Increment 1406: add a table-driven test for all ten ASCII delimiters terminating a literal name; verify token kind, raw spelling and byte offsets. Keep the test in `lexer/lexer_test.go`. Then inspect CI and repair any failures.
