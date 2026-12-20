# Increment 1404 — PostScript name hash semantics correction

Date: 2026-12-20
Branch: `main`

## Goal
Correct ASCII name tokenization to match PostScript Language Reference, Third Edition §3.2. Prevent PDF-style `#xx` name escapes from changing PostScript name values. Preserve radix-number parsing.

## Work plan
- [x] 1404.1 Recheck the existing CI queue and inspect current Lexer implementation/tests.
- [x] 1404.2 Compare name syntax with PLRM Third Edition §3.2 (names and delimiters).
- [x] 1404.3 Remove PDF-style `#xx` decoding from executable, literal and immediately-evaluated ASCII names.
- [x] 1404.4 Preserve valid radix numbers such as `16#FF`; malformed numeric-looking words remain names according to the existing grammar.
- [x] 1404.5 Replace tests that encoded PDF semantics with PostScript literal-hash expectations.
- [x] 1404.6 Update binary-token boundary tests for literal hash-containing names.
- [x] 1404.7 Replace the old PDF-name-escape fuzz oracle with a fuzz property asserting that regular name bytes are preserved exactly.
- [x] 1404.8 Remove obsolete name decoder and decimal-radix-prefix helper plus tests tied only to those helpers.
- [x] 1404.9 Keep all Lexer tests in `lexer/lexer_test.go`.
- [ ] 1404.10 Obtain CI test, gofmt, coverage, race, fuzz and vet results for the final main HEAD; do not mark validation complete until the run targets the final commit.
- [x] 1404.11 Archive the plan and update development plan/status/log.

## Specification basis
PLRM Third Edition §3.2, pp. 27–31: whitespace and delimiter characters terminate tokens; all other characters are regular characters; names may contain regular characters including punctuation. `#` is not listed as a delimiter or as a PostScript name escape. The PDF `#xx` name-escape convention must not be imported into PostScript ASCII name scanning.
- Reference: https://files.connor.zip/blog/resources/pdfs/adobe-postscript-language-reference.pdf#page=43
- Additional syntax excerpt: https://paulbourke.net/dataformats/postscript/psref.pdf#page=41

## Changes
- `lexer/lexer.go`: `scanWord` now returns raw word bytes as the executable name after number/boolean classification; `scanName` preserves raw bytes after the slash prefix. Removed the PDF-style `decodeName` routine and obsolete `hasDecimalRadixPrefix` helper.
- `lexer/lexer_test.go`: updated literal/executable/immediately-evaluated name assertions; tests now cover literal `#00`, `#20`, `#23`, `#2F`, `#FF`, malformed-looking `#GG`, delimiter boundaries, and binary-token boundaries. The old PDF-name escape fuzz oracle was replaced by `FuzzPostScriptNamePreservesHashBytes`.
- Valid numeric radix notation remains handled by `parseNumber` and `numericSyntax`; this change does not alter the radix-number grammar.

## CI state
- Previous stale queued validation runs were cancelled by newer pushes as configured by workflow concurrency.
- Earlier queued runs were cancelled by newer pushes because workflow concurrency uses `cancel-in-progress: true`.
- Run `50602921882` targets `2ea47bafccec79b4423eef27e87cdbf0b51ecd74`, which contains all functional source and test changes in this increment. Its cancelled job `156141708104` was explicitly re-run; the run is now queued again.
- Current main HEAD: `1ade61c2d5ef070171b90fd2be8d6eee1cabfa16`. The only source change after the CI target is a clarifying comment in `scanName`; functional code and test changes are included in the CI target.
- No local Go execution was available. No tests, gofmt, coverage, race, fuzz or vet pass is claimed.

## Next step
Obtain a CI run against the final main HEAD, inspect every step and repair any regression. Then continue PLRM §3.2 delimiter, whitespace and byte-class conformance audit. Do not create separate Lexer test files.
