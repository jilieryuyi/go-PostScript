# Increment 1402 — Mixed ASCII/Binary scanner coverage audit

Date: 2026-12-20
Branch: `main`

## Goal
Audit the remaining LanguageLevel 2/3 mixed ASCII and binary scanner acceptance criteria. Separate proven synthetic boundary behavior from still-missing real-world corpus evidence. Preserve the current CI target while its runner remains queued.

## Planned work
- [x] 1402.1 Recheck the latest source-validation run and queued job before any source push.
- [x] 1402.2 Inspect the scanner dispatch rule for binary token introducers (128–159) and ordinary high bytes (160–255).
- [x] 1402.3 Audit word/name termination, escaped names, literal names, immediately evaluated names, and following binary token boundaries.
- [x] 1402.4 Audit comment and parenthesized-string contexts so introducer bytes are treated as comment/string data rather than binary tokens.
- [x] 1402.5 Cross-check CR/LF/CRLF and opaque binary payload source-position accounting.
- [x] 1402.6 Check repository for checked-in PS/EPS or mixed-encoding corpus files; none are currently present.
- [x] 1402.7 Keep same-module tests consolidated in `lexer/lexer_test.go`; do not duplicate existing synthetic cases.
- [ ] 1402.8 Add licensed real-world mixed-encoding PS/EPS fixtures and record provenance, once suitable fixtures are available.
- [ ] 1402.9 Run lexer and full CI tests on the current source target after the queued job becomes actionable.
- [x] 1402.10 Archive this audit in the plan, status and development log.

## Findings
- `Next()` dispatches bytes 128–159 as binary token introducers only when the scanner is in normal token-scanning context.
- `scanWord` stops before 128–159, making the binary token a token boundary; bytes 160–255 remain name bytes and are covered exhaustively.
- Existing tests cover ASCII number/name followed by binary integer; executable, literal and immediately evaluated names; escaped names; malformed escapes before introducers; all introducer bytes; high-byte name data; comment contents; and parenthesized string contents.
- Binary payload consumption uses opaque advancement, with CR/LF/CRLF segmentation and payload/token-boundary position tests.
- The repository currently contains no checked-in .ps/.eps fixtures or testdata/examples corpus. Synthetic fixtures are useful for boundary contracts but do not establish compatibility with real producer output.
- No evidence-backed scanner defect was found in this pass. No source or test edit was warranted; tests remain in `lexer/lexer_test.go`.

## CI state
- Source-validation SHA: `fce6dc93ff06a8261cd721bf88f18bc9795ac796`.
- Run `50602168481` remains `pending`; job `156139405877` remains `queued` with no executed steps.
- No test, gofmt, coverage, race, fuzz or vet pass is claimed. No local Go execution was available.

## Next step
Obtain suitable redistributable PS/EPS samples that exercise actual mixed encodings, document source/license and expected token streams, then add fixtures in the existing Lexer test module. Do not mark the mixed scanner conformant solely from synthetic cases. Recheck the queued CI run before making any source push.
