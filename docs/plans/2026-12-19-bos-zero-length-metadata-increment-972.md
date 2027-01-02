# BOS in-memory metadata compatibility — Increment 972

## Evidence

CI run 2955 shows many Parser failures with the same cause: manually constructed `BinaryObjectSequenceData` fixtures use the exported `Length` field's zero value to mean "not supplied", while the parser currently treats zero as an authoritative on-disk length. Examples include Type 9 references whose explicit `BinaryArrayReference.Length` is non-zero, Type 3/6 names represented directly as strings or `EncodedSystemName`, and Type 5 strings.
The Lexer BOS decoder already validates on-disk record metadata and constructs the typed payloads. For real decoded records, an actual zero length cannot disagree with a non-empty payload/reference because the decoder builds both from the same record field (and rejects reserved Type 3/6 length zero). The Parser's duplicate checks should therefore treat zero as unspecified for manually constructed in-memory sequence values, while retaining validation for non-zero supplied metadata.

## Scope

- Continue on `main`.
- Keep explicit non-zero metadata consistency checks.
- Treat zero `Length` as unspecified for Type 3/6 name payloads, Type 5 strings, and Type 9 array references.
- Do not relax null/integer/boolean/mark unused-field validation or real fixed-point scale validation.
- Keep tests grouped in `parser/parser_test.go`; no new test file.

## Checklist

- [x] Archive plan before implementation.
- [x] Relaxed only the redundant zero-value metadata checks for Type 3/6 names, Type 5 strings, and Type 9 array references; explicit non-zero mismatches still error.
- [ ] Run Parser coverage tests and inspect the full-suite failure delta.
- [ ] Preserve negative tests for non-zero mismatched metadata.
- [x] Updated plan/status/log.

## Implementation

- `parser.go` now treats `Length == 0` as omitted metadata for manually constructed Type 3/6 name payloads, Type 5 strings, and Type 9 references. Non-zero values still undergo exact consistency validation.
- The Lexer decoder remains responsible for validating actual on-disk BOS fields before creating `BinaryObjectSequenceData`.
- Added `TestBinaryObjectNodeAcceptsZeroAsUnspecifiedLengthMetadata` to existing `parser/parser_test.go`; no new test file.
- Commits: `d28fa9e`, `c2bca0d`, `45c0dfa`.
- Fresh CI pending.

## Acceptance

- Existing manually constructed valid BOS fixtures with omitted Length metadata parse successfully.
- Explicit non-zero mismatches still return SyntaxError.
- Lexer remains the authority for on-disk BOS record field validation.
- 100% Lexer and Parser statement coverage remains enforced.
