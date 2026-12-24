# Increment 3645 — VM deep mixed composite nesting boundaries

- [x] Exercise nested Array, Procedure, and Dictionary delimiters at depths 1, 2, 3, 8, 32, 128, and 512.
- [x] Include repeated delimiter kinds as well as alternating mixed kinds.
- [x] Assert exact opener/closer token sequence at every depth.
- [x] Assert the synthetic EOF is zero-width at the composite boundary and trailing bytes are not consumed.
- [x] Reuse `vm/vm_test.go`; no production change and no new test file.
- [ ] Await user-reported `go test ./... -json -timeout=300s`; ignore CI results.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
