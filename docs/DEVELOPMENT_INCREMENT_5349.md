## Increment 5349 — PDF image sample digest cache lifecycle

- [x] Add focused coverage for digest reuse when the same immutable sample backing buffer is shared repeatedly.
- [x] Verify equal but separately allocated sample buffers resolve to one canonical plane and do not remain retained in the digest cache.
- [x] Verify temporary sample-plane indexes are released after page collection.
- [x] Verify cancellation is returned before mutating sample-plane indexes.
- [ ] Run gofmt, focused PDF sample-sharing tests, render/VM packages, full tests, and vet with Go 1.26.
- **Status: SAMPLE-DIGEST CACHE LIFECYCLE REGRESSIONS ADDED / LOCAL VALIDATION PENDING.** The connected GitHub editing environment has no local Go 1.26 checkout; no formatting, test, or vet pass is claimed.
- **Boundary:** Test-only increment. It validates digest-cache reuse, duplicate-buffer eviction, release behavior, and pre-canceled context handling; it does not claim performance benchmarks or all cancellation interleavings.
- **Next:** Validate increments 5348–5349 with Go 1.26, then profile large multi-page PDF image workloads to confirm hashing and sample retention remain bounded.
