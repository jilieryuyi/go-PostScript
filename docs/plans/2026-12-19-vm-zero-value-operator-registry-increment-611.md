# Increment 611 — zero-value OperatorRegistry concurrency

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without actionable diagnostics; local validation unavailable
- Module: vm
- Scope: exercise the documented zero-value usability of OperatorRegistry under simultaneous first registrations and readers; verify post-panic reuse.
- Existing implementation review: Register initializes the operator map while holding the write lock; Has and Names safely read a nil map; Execute snapshots the callback under the read lock and invokes it after releasing the lock. No production change is planned unless regression coverage exposes a defect.
- Test placement: extend `vm/vm_test.go`; do not create a separate test file.
- Acceptance criteria:
  - [x] A zero-value registry supported concurrent first registration attempts without panic.
  - [x] Concurrent readers called Has and Names while the zero-value registry was initialized.
  - [x] Duplicate first registration had exactly one winner; Names was sorted and contained the name once.
  - [x] The zero-value registry remained usable after a registered callback panicked.
  - [ ] GitHub Actions runs `50435631285` (Go CI) and `50435631288` (Runner Diagnostic) completed with failure; summaries do not provide an actionable root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block the next increment.
  - [ ] GitHub Actions runs `50435631285` (Go CI) and `50435631288` (Runner Diagnostic) completed with failure; summaries do not provide an actionable root cause. Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed. CI failure does not block the next increment.

- Test commit: `20510a72a791f7a750ff5d6c4a578a11ee496988`.
