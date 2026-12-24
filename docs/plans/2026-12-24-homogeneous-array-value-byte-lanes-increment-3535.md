# Increment 3535 — Homogeneous Number Array Value byte lanes

Date: 2026-12-24

## Goal
Complete byte-lane coverage for every assigned numeric representation of binary token type 149 (Homogeneous Number Array).

## Scope
- Add `TestLexHomogeneousNumberArrayValueByteLanesExhaustive` to the existing `lexer/lexer_test.go`.
- Cover all 100 assigned selectors: 68 32-bit representations and 32 16-bit representations across ranges 0–49 and 128–177.
- For each representation, exercise every byte lane with all 256 byte values.
- Cover signed 32-bit and 16-bit fixed-point interpretation, all scales, big/little endian payloads, IEEE float32, and host-native float32 selectors.
- Assert decoded Go value type and exact numeric value.
- No production change and no new test file.

## Coverage
- 32-bit representations: 68 × 4 × 256 = 69,632 cases.
- 16-bit representations: 32 × 2 × 256 = 16,384 cases.
- Total: 86,016 value-byte cases.
- The selector count is 68; fixed-point and real representations are checked against their own scale and byte-order semantics.

## Acceptance
- Static review confirms all 68 assigned selectors are enumerated and every byte lane receives every byte value.
- User local `go test ./... -count=1 -v -timeout 300s` validation pending.
- CI results are ignored.

## Progress
- [x] Exhaustive test added to existing lexer test file.
- [x] Committed on `main`.
- [x] User reports full `go test ./... -count=1 -v -timeout 300s` passed; Increment 3535 accepted without rerunning tests.
