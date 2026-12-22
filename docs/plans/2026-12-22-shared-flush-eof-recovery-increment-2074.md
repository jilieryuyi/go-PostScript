# Increment 2074 — Shared ReadWrite Flush EOF recovery

## Scope
Verify that a shared endpoint's Flush can publish readable bytes after the File has observed EOF, including when Flush reports an error after publishing.

## Work
- [x] Add a shared ReadWrite endpoint test double that buffers writes until Flush.
- [x] Observe EOF and BytesAvailable == -1 before publication.
- [x] Simulate host-side publication during Flush, with Flush returning a sentinel error.
- [x] Verify the error remains observable and subsequent Read sees the newly published byte.
- [x] Reuse vm/vm_test.go; no production change or extra test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Test commit: 155523738c91eb6a0ef3d056041e3084e648aa5e.
- Audit: File.Flush invalidates shared EOF state after invoking the writer flusher, before returning its error. The regression test covers this state transition.

## Status
Regression authoring complete. Runtime validation and hosted CI pending; no test pass is claimed.
