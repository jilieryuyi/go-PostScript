# Increment 3621 — Homogeneous-number-array finite-real validation

## Goal
Align Parser regression coverage with the existing PostScript real-number validation contract: reject NaN and infinities, while preserving the sign bit of finite zero values during AST materialization.

## Changes
- Replaced the contradictory special-value acceptance test in parser/parser_test.go with TestParseHomogeneousNumberArrayPreservesSignedZeroValues.
- Extended TestParseRejectsInvalidHomogeneousNumberArrayElements to cover NaN and both infinities with the explicit non-finite-real error.
- Kept tests in the existing parser test file; no production code or new test file.

## Validation
- Increment 3620: user reports `go test ./... -json -timeout=300s` passed completely; record that feedback for the prior revision.
- Increment 3621: implementation committed; await a fresh user-reported full-suite result.
- Hosted CI is intentionally ignored.

## Progress
IMPLEMENTED / 90% — validation pending.
