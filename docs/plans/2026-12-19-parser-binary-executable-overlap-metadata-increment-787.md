# Increment 787 — Binary executable flags, overlapping references, and envelope metadata

- [x] Inspect binary-object materialization and lexer sequence metadata fields.
- [x] Archive this plan on main before implementation.
- [ ] Add focused fuzz/property tests to existing `parser/parser_test.go`; do not add test files.
- [ ] Cover executable/literal flags for Name (type 3), String (type 5), ImmediatelyEvaluatedName (type 6), and array (type 9), including encoded system-name literal metadata.
- [ ] Cover overlapping and partially overlapping array references, plus shared children, and assert each materialized subtree is correct and finite.
- [ ] Cover BinaryObjectSequence TokenType, Tag, Executable, and TotalSize metadata behavior as currently represented by the parser; avoid asserting unsupported validation that does not exist.
- [ ] Cover nested binary arrays mixed with text composites and ordinary atoms in one top-level token stream.
- [ ] Keep production code unchanged unless a concrete failing contract is identified.
- [ ] Record CI results; CI failures do not block the next increment.
- [ ] Runtime validation is pending unless explicitly executed.
