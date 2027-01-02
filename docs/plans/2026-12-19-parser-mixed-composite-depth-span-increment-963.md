# Parser mixed-composite depth source-span fixtures — Increment 963

## Evidence

Runner Diagnostic #2527 after Increment 962:
- The many-root failure atomicity target no longer appears in the Parser failure list; the stale unused-local compile error is also gone.
- Lexer coverage remains 99.4%; Parser coverage remains 97.5%.
- FuzzParserMixedCompositeDepthBoundaries still fails successful-depth and depth-overflow seeds because closers are appended inner-to-outer while synthetic offsets are generated in reverse order. The second closer therefore starts before the first closer ends.
- Separate remaining Parser failures include BOS resolver parity, shared/cyclic BOS graph invariants, and deep composite BOS source spans. Object package and VM tests also fail; those are separate increments.

## Scope

- Continue directly on main.
- Fix only closing-token source positions in FuzzParserMixedCompositeDepthBoundaries in parser/parser_test.go.
- Generate closer positions in append order using a monotonically increasing stream index.
- Keep EOF after the final closer.
- No production code changes and no new test files.

## Checklist

- [x] Archive this plan before implementation.
- [x] Changed inner-to-outer closer positions to use append-order stream indices, keeping all source spans monotonic.
- [x] Runner Diagnostic #2529 confirms `FuzzParserMixedCompositeDepthBoundaries` no longer appears in the failure list. Full suite remains failing on independent BOS resolver/cycle/deep-BOS and object/VM cases.

## Acceptance

- Valid mixed-composite nesting reaches configured depth without source-span prevalidation errors.
- Over-depth inputs reach the intended depth diagnostic.
- Token positions remain strictly ordered and EOF remains zero-width.
