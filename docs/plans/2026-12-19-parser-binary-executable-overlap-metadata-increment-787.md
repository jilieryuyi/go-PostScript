# Increment 787 — Binary executable flags, overlapping references, and envelope metadata

- [x] Inspect binary-object materialization and lexer sequence metadata fields.
- [x] Archive this plan on main before implementation.
- [x] Add focused fuzz/property tests to existing `parser/parser_test.go`; do not add test files.
- [x] Cover executable/literal flags for Name (type 3), String (type 5), ImmediatelyEvaluatedName (type 6), and array (type 9), including encoded system-name literal metadata.
- [x] Cover overlapping and partially overlapping array references, plus shared children, and assert each materialized subtree is correct and finite.
- [x] Cover BinaryObjectSequence TokenType, Tag, Executable, and TotalSize metadata behavior as currently represented by the parser; avoid asserting unsupported validation that does not exist.
- [x] Cover nested binary arrays mixed with text composites and ordinary atoms in one top-level token stream.
- [x] Kept production code unchanged; added test coverage only.
- [ ] Record CI results; CI failures do not block the next increment.
- [ ] Runtime validation is pending unless explicitly executed.


## CI outcome

Go CI run `50461539877` and Runner Diagnostic run `50461539857` failed for implementation commit `038bbb36c31a554ae0b838372198c99a44d8e462`. Both job records expose no steps and no logs URL; root cause is unknown. This does not block subsequent development.
