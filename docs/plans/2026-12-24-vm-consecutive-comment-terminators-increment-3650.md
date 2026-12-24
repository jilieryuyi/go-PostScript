# Increment 3650 — VM scanner consecutive comment terminator transitions

## Goal
Verify consecutive PostScript comments with different legal line terminators do not interfere with composite delimiter tracking.

## Coverage
- CR-terminated comment containing misleading Array/Procedure/Dictionary delimiters.
- LF-terminated comment containing misleading delimiters.
- Form Feed-terminated comment containing misleading delimiters.
- Exact token kinds and zero-width synthetic EOF at the end of the scanned Array.

## Implementation
- Extended `TestScanOneTokenIgnoresCompositeDelimitersInsideStringsAndComments` in `vm/vm_test.go`.
- Reused the existing VM test module file; no additional test file.
- No production code changes.

## Validation
- Status: IMPLEMENTED / VALIDATION PENDING / 90%.
- Await user-reported `go test ./... -json -timeout=300s`.
- GitHub Actions / CI results are intentionally ignored.
