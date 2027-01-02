# Increment 1939 — Lexer/Parser/BOS recovery and source-state audit

## Scope
Review lexical and syntactic error handling, binary object sequence framing, cursor recovery, and cross-layer source state.

## Findings
- Lexer.Next advances incrementally and returns one lexical error at a time; All intentionally returns no partial token slice on error. Existing tests explicitly distinguish these contracts and verify deterministic recovery/EOF behavior.
- Standalone binary tokens and homogeneous number arrays validate headers and payload bounds before publishing tokens. Truncated and malformed inputs have explicit cursor/next-state parity tests.
- BOS decoding validates normal and extended framing, record-region integrity, character-data offsets, array references, and declared lengths. Payload advancement occurs only after successful decode; semantic/decode failures preserve the payload cursor for caller-controlled recovery.
- CRLF accounting is explicitly handled across staged header reads and opaque payload boundaries, with split-boundary tests.
- Parser source entry points lex the complete source before parsing. Structural preflight prevents resolver side effects on malformed streams; composite parsers roll back cursor/depth on failure, and Parse caches a stable outcome.
- BOS materialization preflights reachable references and budgets before resolver invocation; failed roots and resolver panics roll back materialization budget and preserve parser failure boundaries.

## Existing regression coverage
The existing lexer/lexer_test.go and parser/parser_test.go already consolidate extensive malformed-input matrices, cursor recovery, source-position invariants, resolver side-effect ordering, cache behavior, and fuzz targets. No additional files are warranted.

## Decision
No evidence-backed defect or material regression gap was found. No speculative source or test changes were made.

## Validation
- [x] Source paths reviewed.
- [x] Existing recovery and fuzz coverage reviewed.
- [x] Development plan/status/log updated.
- [ ] Local gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and 100% Lexer/Parser statement coverage.
- [ ] Hosted CI acceptance.

## CI note
The Go CI workflow is path-filtered to Go source, module files, workflow files, and corpus fixtures. This documentation-only audit commit does not trigger it. The latest visible queued runs belong to earlier source commits; they are not evidence of validation for this revision.

## Status
Audit complete; validation pending. No local Go test execution is claimed.
