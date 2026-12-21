# Increment 2026 — copy operand-range error classification

## Scope
Align PostScript `copy` range failures with the VM's explicit `rangecheck` classification while preserving typed stack-underflow behavior and failure atomicity.

## Implementation
- Classify negative or excessive integer-count copies as `rangecheck`.
- Classify source array/string lengths that exceed destination capacity as `rangecheck`.
- Preserve current type, access, malformed-payload, stack-overflow, and dictionary-copy behavior outside this scope.

## Tests
- Extend the existing `vm/vm_test.go` copy regression group; do not create a separate test file.
- Cover integer-count and composite-capacity range failures.
- Assert the exact operand stack and destination contents remain unchanged.

## Validation
- [ ] gofmt, focused VM tests, `go test ./...`, Race, configured Fuzz, Vet, and Lexer/Parser coverage.
- [ ] Inspect hosted CI run #5476 for the preceding Increment 2025 source and any later run for this increment.
- Local Go execution is unavailable in this GitHub editing workflow; do not claim unexecuted checks passed.
