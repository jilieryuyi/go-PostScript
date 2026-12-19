# Lexer radix-lookalike and token-boundary corrections — Increment 971

## Evidence

CI run 2955 confirms:
- Go formatting now passes.
- Lexer and Parser coverage gates pass at 100%.
- Full suite and race suite still fail.
- Lexer tests identify inconsistent handling of numeric-looking radix words: `16#`, `16#gg`, `37#z`, `1#1`, and oversized decimal radix prefixes are expected to remain executable names, but generic name decoding currently interprets the `#` as a malformed name escape.
- The all-trivia Form Feed position expectation and the all-string-escape fixture were inconsistent with their intended semantics; both were corrected in the existing `lexer/lexer_test.go`.

## Scope

- Continue directly on `main`.
- Preserve valid PostScript radix integers and out-of-range numeric diagnostics.
- Treat decimal-prefix radix lookalikes that fail numeric syntax as ordinary executable names, without weakening malformed escapes in ordinary/literal names.
- Keep tests in `lexer/lexer_test.go`; do not create test files.
- Leave ASCII85 and BOS failures for separate planned increments.

## Checklist

- [x] Archive plan before implementation.
- [x] Correct the string escape fixture to test a single unknown escape.
- [x] Corrected line-ending invariant fixtures that encoded literal backslash-plus-letter pairs instead of CR/LF/CRLF bytes.
- [x] Align Form Feed EOF position with same-line whitespace semantics.
- [x] Added decimal radix-prefix disambiguation in executable word scanning; invalid numeric-looking radix words bypass name-escape decoding while ordinary malformed name escapes still error.
- [ ] Run focused Lexer tests through CI and inspect failures.
- [x] Updated plan/status/log incrementally.

## Implementation

- `hasDecimalRadixPrefix` recognizes a decimal base prefix before `#` independent of numeric validity.
- `scanWord` still parses valid radix integers first and still reports out-of-range valid numeric syntax; only failed decimal-prefix candidates are preserved as executable names.
- Existing tests in `lexer/lexer_test.go` cover numeric lookalikes, malformed non-numeric name escapes, actual line-ending bytes, and string continuation boundaries.
- Production commit: `b87d2be`. Test fixture corrections: `30b9e8a`, `97dbd36`.
- Fresh CI pending.

## Acceptance

- Valid radix integers retain their existing Integer behavior.
- Invalid numeric-looking radix forms listed above remain Name tokens with original text.
- Malformed `#` escapes in non-numeric names continue to return LexError.
- No new test file is added.
