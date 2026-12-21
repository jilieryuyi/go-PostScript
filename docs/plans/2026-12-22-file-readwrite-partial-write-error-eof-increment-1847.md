# Increment 1847 — partial shared writes with errors update EOF consistently

## Goal
Verify that bytes successfully written to a shared ReadWrite endpoint become readable and clear a previously observed EOF, even when the writer also reports an error for the same partial write.

## Changes
- Add a small partial-error shared buffer test double.
- Reuse object/object_test.go for the regression.
- Verify Write returns the accepted byte count and original writer error.
- Verify the accepted byte is readable, EOF is cleared only for the successful progress, and EOF returns after the appended byte is consumed.
- No production change and no additional test file.

## Progress
- [x] Add partial-write-with-error shared endpoint fixture.
- [x] Verify byte count and original write error are preserved.
- [x] Verify appended byte is readable after clearing EOF and EOF returns after exhaustion.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
