# Increment 3644 — VM mixed composite nesting order matrix

- [x] Enumerate all six permutations of Array, Procedure, and Dictionary nesting.
- [x] Build correctly nested mixed-delimiter inputs for each permutation.
- [x] Verify `scanOneToken` returns exactly the requested composite and emits the expected opener/closer sequence.
- [x] Verify the synthetic EOF is zero-width at the end of the composite, before trailing input.
- [x] Reuse `vm/vm_test.go`; no production change and no new test file.
- [ ] Await user-reported `go test ./... -json -timeout=300s`; ignore CI results.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
