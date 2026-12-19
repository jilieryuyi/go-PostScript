# Increment 710 — arbitrary token stream AST executable invariants

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Extend the existing arbitrary-token-stream fuzz validator to verify PostScript executable/literal semantics in addition to node kinds, child structure, and maximum depth.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] Extend the existing FuzzParserArbitraryTokenStreams AST validator.
- [ ] Assert Executable for all ordinary atom token kinds, including EncodedName literal-bit semantics.
- [ ] Assert Executable for each composite form represented by the fuzz generator: bracket arrays, procedures, dictionaries, BOS roots, homogeneous number arrays, and generated BOS array references.
- [ ] Assert every AST node token has a non-inverted source span.
- [ ] Update development plan, status, and log.
- [ ] Execute gofmt and Go tests/fuzz/race/vet only if execution environment is available; report observed status only.

## Constraints
- Reuse parser/parser_test.go and the existing FuzzParserArbitraryTokenStreams target.
- No new test file, no production changes.
- Preserve the existing cache and AST shape assertions.
- CI failures do not block subsequent increments; do not claim unexecuted tests passed.
