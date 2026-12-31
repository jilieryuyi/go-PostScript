# Increment 5784: deterministic EPS/PDF corpus sampling tests

## 2026-12-31 — Increment 5784: isolate and test deterministic PDF corpus sampling

- Extracted the per-directory evenly spaced selection into `evenlySpacedEPSPDFSampleIndices`, keeping the repository corpus test bounded at four references per directory.
- Added table-driven tests for empty input, zero/negative limits, all-candidates-fit, one-sample behavior, endpoint coverage, and unique strictly increasing indices.
- The real corpus test now uses the same tested selector instead of embedding selection arithmetic in the rendering loop.
- Validation remains pending: `go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=120s`.
- The current root `debug.log` is stale: it checks out Increment 5782 and runs only VM `rlineto` tests. It does not validate Increment 5783 or 5784. No Go test pass is claimed.
- Scope is test-infrastructure correctness; no production renderer behavior or PDF visual-fidelity claim changes.

