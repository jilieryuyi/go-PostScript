# Increment 3510 — BOS object-type byte-domain conformance

## Goal
Exhaust the seven-bit BOS object-type code space and both executable-attribute states for all four standard BOS token encodings.

## Normative basis
- PLRM Third Edition §3.14.2, Figure 3.3 and Table 3.27: object type occupies the low seven bits; the high bit records executable status.
- Standard assigned object types are 0–6, 9 and 10. All other low-seven-bit codes are undefined and must be rejected.

## Changes
- Add `TestLexBinaryObjectSequenceObjectTypeByteDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Enumerate all 128 low-seven-bit type codes, both executable states, and token types 128–131 (1,024 combinations).
- For assigned types, construct minimally valid records (including -1 system-name-index lengths for name types) and assert type/executable metadata.
- For unassigned codes, assert deterministic undefined-type rejection.
- Keep the existing more detailed field-validation and unreachable-record tests unchanged.

## Validation
- Static review confirms 9 assigned type codes are accepted and 119 unassigned codes are rejected in both executable states and all four BOS encodings.
- User reports the latest-main full `go test ./... -count=1 -v -timeout 300s` passed; no duplicate test run was performed.
- This closes the object-type code-field domain only; object-specific field constraints and real-world external BOS corpus remain separate requirements.

## Code commit
- `bb937e4ad2fefc0c8cedef1550ee14ced42d47de`

## Status
VERIFIED / 100% for the BOS object-type byte-domain scope.