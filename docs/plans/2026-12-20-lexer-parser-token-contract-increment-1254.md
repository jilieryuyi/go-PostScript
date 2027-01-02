# Increment 1254 — Lexer/Parser token contract audit

Date: 2026-12-20
Branch: `main`

## Scope and evidence
- Reviewed `lexer/lexer.go`, `lexer/binary.go`, `lexer/lexer_test.go`, `parser/parser.go`, and `parser/parser_test.go`.
- Checked exact token text against source byte spans, EOF stability, source coordinate monotonicity, payload-kind validation, binary primitive and BOS decoding, BOS name attributes, and AST token preservation.
- Existing lexer fuzz target `FuzzLexerTokenSpansAreMonotonicAndLossless` asserts every non-EOF token's Text equals the exact source byte slice selected by Start/End offsets.
- Existing parser tests cover token text/value/source-span preservation, malformed kind/value combinations, finite-real validation, BOS type 3 and type 6 name semantics, resolver timing, and AST metadata.
- Form Feed behavior is intentional and tested: it terminates comments and is whitespace, but does not increment the physical line counter. BOS Type 6 immediate names intentionally do not inherit the ordinary-name executable attribute.

## Tasks
- [x] Archive this audit plan before recording conclusions.
- [x] Inspect lexer token construction and binary token source spans.
- [x] Inspect parser token-kind, source-span, and payload validation.
- [x] Inspect BOS object type 3/6 mapping, resolver paths, and executable/literal attributes.
- [x] Review existing exact-span fuzz and parser metadata regression tests.
- [x] Record intentional Form Feed and Type 6 semantics; do not change behavior without specification evidence.
- [x] No concrete cross-module token-contract defect was established in this audit; avoid redundant tests and behavior changes.
- [x] Record next increment: audit BOS binary real/fixed-point conversion and finite-value policy end-to-end, reconciling lexer decoder behavior with parser validation and documenting the intended boundary before any change.
- [ ] Run focused/full tests, coverage, fuzz, race, and vet when an execution environment is available.
- [x] Inspect prior Go CI #3385: still queued with no status checks; not a pass.

## Validation
- Source and test suite were inspected through GitHub.
- No Go test, coverage, fuzz, race, or vet command was executed in this increment.
- Previous Go CI run #3385 remains queued when last checked; it is not a pass.
