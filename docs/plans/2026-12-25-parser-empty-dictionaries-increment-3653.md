# Increment 3653 — Empty and nested empty dictionaries

## Goal
Cover valid PostScript empty dictionary syntax and nested empty dictionary values.

## Scope
- Parse a top-level empty `<< >>` dictionary.
- Parse a second dictionary containing a literal-name key and a nested empty dictionary value.
- Assert DictionaryNode kind, literal (non-executable) semantics, operand counts, key token kind/value, and source ordering.

## Implementation
- Added `TestParseEmptyAndNestedEmptyDictionaries` to existing `parser/parser_test.go`.
- No production code changes and no additional test files.

## Validation
- IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- Ignore CI results.
