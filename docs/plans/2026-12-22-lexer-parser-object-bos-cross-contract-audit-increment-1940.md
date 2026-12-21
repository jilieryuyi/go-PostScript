# Increment 1940 — Lexer/Parser/Object/BOS cross-module contract audit

## Scope
Trace source tokens through parser nodes into runtime object representations, with particular attention to BOS sequence identity, source spans, and error boundaries.

## Contract findings
- Lexer tokens carry typed payloads and byte-oriented Start/End positions. Parser preflight validates token kinds, payload shapes, source-coordinate consistency, and source order before resolver callbacks can run.
- Parser maps array/procedure/dictionary delimiters to composite nodes, validates homogeneous numeric-array payloads before materializing atom children, and preserves the enclosing token span for generated children.
- BOS roots carry their owning BinaryObjectSequenceData. Referenced arrays are represented by ArrayStart nodes with BinaryArrayReference metadata; cycle-closing edges are leaf nodes retaining that reference and per-edge executable metadata.
- Object.Convert keys BOS runtime-array identity by owning sequence pointer plus reference offset and length. It publishes placeholders before converting children to close recursive references, while distinct BOS sequences remain isolated even when offsets/lengths match.
- Object conversion preserves Node token source spans and executable metadata; malformed node/token kind and payload mismatches fail conversion rather than being silently coerced.
- Parser rollback, BOS source-span propagation, resolver side-effect preflight, and conversion depth limits have dedicated regression coverage.

## Existing regression coverage
- parser/parser_test.go: token/source span validation, mixed source forms, BOS shared/mutual/self references, cycle/depth boundaries, resolver ordering, rollback, and cross-token payload identity.
- object/object_test.go: conversion payload validation, conversion depth/cycle rejection, BOS identity cache scoping, and runtime composite alias/cycle semantics.
- Tests remain grouped in the existing package-level test files; no new test files are needed.

## CI
- Canonical Go CI push filter includes Go source, go.mod/go.sum, .github/workflows, and parser corpus fixtures.
- Focused parser/lexer coverage workflow is manual-dispatch only and enforces 100.0% statement coverage for both packages.
- This audit is documentation-only and therefore does not trigger the canonical Go CI workflow.
- Latest visible hosted runs #5336–#5347 remain queued on earlier source SHAs; they do not validate this revision.

## Decision
No evidence-backed cross-module defect or material regression gap was found. No speculative production/test changes were introduced.

## Acceptance
- [x] Cross-module source contracts reviewed.
- [x] Existing consolidated tests reviewed.
- [x] CI trigger and coverage policy reviewed.
- [ ] Local gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and strict package coverage.
- [ ] Hosted CI completion.

## Status
Audit complete; validation pending. No local Go execution is claimed.
