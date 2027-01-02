# Increment 2073 — Concurrent Read/Write and Close serialization

## Scope
Verify that Close waits for in-flight host Read and Write calls, then finalizes the resource exactly once.

## Work
- [x] Add a blocking shared ReadWrite endpoint with independently controlled Read and Write paths.
- [x] Verify Close cannot complete while Read is blocked in the endpoint.
- [x] Verify Close cannot complete while Write is blocked in the endpoint.
- [x] Verify the in-flight operation completes before Close and the underlying closer is called once.
- [x] Reuse vm/vm_test.go; no production code or extra test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Test commit: 781ec81a9bd2c62e2e2640a5ce76f49e4904397e.
- Audit: File.Read, File.Write, and File.Close hold the same mutex during host I/O, so Close serializes behind active reads and writes. No production defect established; no production change needed.

## Status
Regression authoring complete. Runtime validation and hosted CI pending; no test pass is claimed.
