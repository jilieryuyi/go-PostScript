# Increment 1255 — Binary real and fixed-point policy

Date: 2026-12-20
Branch: `main`

## Scope
Audit IEEE-754 binary32 and fixed-point conversions across standalone binary tokens, homogeneous number arrays, and Binary Object Sequences (BOS), including byte order, native-real encodings, signed zero, subnormals, finite extrema, NaN, and infinities.

## Initial findings
- Standalone binary Real tokens decode IEEE binary32 bit patterns into float64 without prematurely rejecting NaN/Infinity; Parser atom validation rejects non-finite values.
- BOS Type 2 real records use Length=0 for IEEE binary32 and Length=1..31 for signed 32-bit fixed-point. Parser validates the resulting real as finite.
- Homogeneous-array representations 48/49 and 176/177 decode IEEE/native binary32; fixed-point representation scale zero is represented as Integer, positive scales as Real.
- Parser's homogeneous-array payload validator rejects non-finite float64 elements before AST materialization.
- Existing lexer tests exhaust assigned representation bytes and cover signed fixed-point boundaries and IEEE exceptional patterns. Parser tests cover BOS IEEE exceptional patterns and synthetic homogeneous-array non-finite rejection.
- Gap identified: no direct source-to-AST regression appears to exercise raw homogeneous-number-array IEEE/native payloads containing NaN and infinities. This is a cross-module validation boundary worth locking down without changing decoding semantics.

## Tasks
- [x] Archive plan before implementation.
- [x] Audit standalone Real, BOS Type 2, and homogeneous-number-array decoding paths.
- [x] Reconcile byte-order/native-real handling and fixed-point scale-zero semantics.
- [x] Add parser-level source-to-AST regression for homogeneous IEEE/native real representation codes (48, 49, 176, 177), rejecting NaN and both infinities.
- [x] Keep the regression in existing `parser/parser_test.go`; no new test file created.
- [ ] Run focused/full tests, coverage, fuzz, race, and vet when an execution environment is available.
- [x] Inspect CI for code and documentation commits; the test commit run #3386 was cancelled, while the following style commit run #3387 remained queued. Neither is a pass.

## Validation constraints
- Local Go execution availability is not established in this workflow; never report unexecuted tests as passing.
- Previous Go CI run #3385 has since completed as cancelled. The new run #3387 remains queued; neither is a pass.

## Implementation
- Added `TestParseHomogeneousIEEE754NonFiniteSourceToAST`, covering 4 representations × 3 exceptional patterns (positive infinity, negative infinity, quiet NaN). It lexes actual binary source bytes, then asserts Parser returns the expected `*SyntaxError` at the array token position.
- No runtime behavior changed; the regression protects the existing finite-real policy at the Lexer/Parser boundary.
