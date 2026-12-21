# Increment 1599 — file-form token operator

## Goal
Complete the LanguageLevel 1 file overload of `token`, using caller-authorized runtime File objects and the existing lexer/parser conversion pipeline.

## Work items
- [x] Dispatch token for both StringKind and FileKind operands.
- [x] Skip leading PostScript whitespace and comments in file input.
- [x] Read atomic names/numbers through their token boundary; consume one whitespace terminator and the closing delimiters `)`, `>`, `]`, while preserving opening delimiters for the next token.
- [x] Read strings and balanced arrays/procedures/dictionaries through their closing delimiter.
- [x] Parse the extracted source with the existing lexer/parser/object conversion path.
- [x] Return the file-form stack results: token, true; at EOF return false.
- [x] Preflight maximum result stack growth before consuming stream bytes.
- [x] Group file-form token tests in existing vm/vm_test.go.
- [ ] Hosted CI: gofmt, full tests, Race, all three Fuzz targets, Vet, and Lexer/Parser 100% statement coverage; repair failures.

## Semantics and boundaries
- Atomic tokens consume one trailing whitespace byte and the closing delimiters `)`, `>`, `]`; opening delimiters `/`, `(`, `<`, `[`, `{` remain unread for the next token.
- Composite objects and literal strings stop at their own closing delimiters; trailing bytes are not consumed.
- Leading whitespace and comments are consumed as lexical trivia.
- Closed/unreadable files and insufficient operand-stack capacity fail before reading.
- Syntax errors preserve the operand stack; malformed source may have been consumed up to the point the parser can diagnose it.
- The file form replaces its input file with the token and appends true, so it reserves one additional stack slot before reading.

## Progress
Implementation and grouped VM tests committed directly to main; hosted CI acceptance pending.
