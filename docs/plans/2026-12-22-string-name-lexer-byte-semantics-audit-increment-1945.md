# Increment 1945 — String/name/lexer byte-semantics audit

## Scope
Audit byte-level PostScript lexical semantics and parser handoff for strings, names, and source positions.

## Findings
- Lexer source offsets and columns are byte-oriented. Token.Text retains original source spelling while Token.Value carries decoded strings or parsed values. Existing tests explicitly cover UTF-8 byte positions and arbitrary high-byte preservation.
- Literal, executable, and immediately evaluated names preserve source bytes. Empty names are accepted; slash prefixes alone determine name kind; delimiters and binary introducers terminate names. Hash sequences remain literal PostScript name bytes rather than PDF-style escapes.
- Literal strings support nesting, named escapes, octal escapes consuming at most three digits with byte truncation, unknown escapes that drop the backslash, and CR/LF/CRLF source normalization. Escaped LF/CR/CRLF continuations preserve byte offsets and line positions.
- Hex strings accept the PostScript whitespace set, reject invalid bytes at the offending byte position, pad a final odd nibble with a zero low nibble, and preserve adjacent token boundaries.
- ASCII85 validation covers whitespace, tuple length, zero shorthand, overflow, terminators, and trailing data. Binary object/name/string payload paths retain opaque source bytes.
- Existing tests cover token span monotonicity/losslessness, arbitrary byte fuzzing, byte classifier exhaustiveness, lexer error recovery, and parser source-span handoff.
- Extensive coverage already resides in lexer/lexer_test.go and parser/parser_test.go. No evidence-backed defect or material regression gap was identified; no speculative source/test changes or additional files were made.

## CI and validation
- Latest visible Actions runs #5338–#5347 remain queued on earlier source SHAs.
- Documentation-only changes do not trigger the path-filtered Go CI workflow.
- No local Go tests were executed or claimed.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, hosted CI acceptance.

## Status
Audit complete; validation pending.
