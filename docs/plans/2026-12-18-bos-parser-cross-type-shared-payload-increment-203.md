# Increment 203 — BOS Parser end-to-end cross-type shared payload

## Goal

Close the Lexer-to-Parser integration gap for a BOS Name and String that alias the exact same trailing payload bytes. Existing Parser end-to-end coverage exercises overlapping and contained character ranges, but this increment specifically asserts exact cross-type aliasing through the public `ParseSource` path.

## Scope

- Add one table-driven test to the existing `parser/parser_test.go`.
- Exercise BOS token types 128–131.
- Construct a literal Name (Type 3) and String (Type 5) that both reference offset 16, length 3.
- Use `ParseSource` so the test covers lexing, token cloning, BOS materialization, and AST construction.
- Assert the wrapper/root shape, child token kinds, values, text, executable attributes, and retained BOS metadata.
- No new test file; no production changes unless the test reveals a concrete defect.

## Checklist

- [x] Review existing Parser BOS graph, cloning, and ParseSource integration coverage.
- [x] Identify exact cross-type shared-range integration as a focused gap.
- [x] Archive this plan before implementation.
- [ ] Add end-to-end test in existing Parser test file.
- [ ] Update development status and development log.
- [ ] Run gofmt and focused/full tests if Go execution is available; otherwise record exact verification limitation.
- [ ] Inspect push workflow runs and commit status.

## Completion criteria

All four BOS encodings parse the shared bytes as both a literal Name and a String, preserving the distinct token kinds and values through the public API. Do not mark tests as passing without actual Go command output.
