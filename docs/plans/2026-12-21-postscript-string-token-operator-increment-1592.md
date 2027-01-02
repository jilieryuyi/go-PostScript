# Increment 1592 — string token operator

## Goal
Implement the LanguageLevel 1 `token` operator for PostScript strings, returning the first parsed object, a shared view of the remaining string, and true; return false when the string contains no token.

## Work items
- [x] Register `token` in the standard operator registry.
- [x] Scan exactly one top-level object, balancing arrays, procedures, and dictionaries.
- [x] Parse the selected token with the existing lexer/parser/object conversion pipeline.
- [x] Preserve the remainder as a shared string slice with inherited access permissions.
- [x] Verify a read-only source produces a read-only remainder view.
- [x] Preserve trailing malformed source when the first token is already complete.
- [x] Return false for whitespace/comment-only strings.
- [x] Preserve the input operand on lexical, syntax, access, and result-stack-capacity errors.
- [x] Group all regression cases in the existing `vm/vm_test.go`.
- [ ] Hosted CI: gofmt, full tests, Race, all three Fuzz targets, Vet, and Lexer/Parser 100% statement coverage; fix all failures.

## Scope
This increment implements the string form of `token`. The file form remains deferred to a separate increment. Runtime File objects now exist, but streaming tokenization, delimiter pushback, and stack-capacity rollback need a dedicated design and regression set.

## Semantics
Successful stack result (bottom to top): post-string view, parsed object, true. If no token is present, the source string is replaced by false. A failed scan/parse/access check or insufficient stack capacity leaves the source operand untouched.

## Progress
Implementation and grouped VM tests committed directly to `main`; hosted CI acceptance pending.
