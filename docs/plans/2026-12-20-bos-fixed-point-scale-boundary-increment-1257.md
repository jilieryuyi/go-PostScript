# Increment 1257 — BOS fixed-point scale and homogeneous integer boundaries

Date: 2026-12-20
Branch: `main`

## Objective
Audit fixed-point and integer conversion semantics in Binary Object Sequences (BOS), especially Type 2 fixed-point real records and homogeneous integer arrays. Establish exact behavior for signed endpoints, scale values, integer-vs-real AST typing, byte order, and overflow boundaries.

## Scope
- BOS Type 2 real record decoding for Length=0 IEEE binary32 and Length=1..31 signed fixed-point.
- Scale-zero behavior and positive scale conversion, including sign handling and precision.
- Homogeneous integer-array representations, signed/unsigned interpretation, element width, and integer overflow.
- Parser materialization and finite-real checks after Lexer decoding.
- Existing consolidated tests in `lexer/lexer_test.go` and `parser/parser_test.go`.

## Ordered tasks
- [x] Archive this increment before implementation changes.
- [ ] Map all BOS Type 2 and homogeneous integer-array decoding branches to their tests.
- [ ] Verify signed minimum/maximum values and scale boundary values across BE/LE/native-real variants.
- [ ] Check AST value type and exact numeric value for scale zero versus positive scale.
- [ ] Add only missing regression cases to existing module test files.
- [ ] Modify runtime behavior only after a minimal reproducible semantic defect is established.
- [ ] Run gofmt, focused Lexer/Parser tests, full suite, coverage, race, fuzz, and vet in CI.
- [ ] Inspect Go CI #3387 before source pushes; avoid cancelling its queued run without a deliberate decision.
- [ ] Update plan/status/log with exact commits and validation outcomes.

## CI baseline
- Main HEAD when archived: documentation-only follow-up after source commit `aebaf01b7e94d40dcbede827738e40129925f37d`.
- Go CI #3387 (run ID `50562947703`) remains queued with no executed steps. It is not a pass.
- Recent #3385 and #3386 runs were cancelled; do not infer test success from cancellation.

## Test organization
Keep Lexer tests in `lexer/lexer_test.go` and Parser tests in `parser/parser_test.go`; do not create one-file-per-case tests.

## Status
Plan archived; audit and implementation tasks pending. No local Go execution or successful CI result is claimed.
