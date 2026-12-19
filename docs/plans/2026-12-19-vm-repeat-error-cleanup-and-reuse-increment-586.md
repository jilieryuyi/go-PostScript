# Increment 586 — repeat error cleanup and interpreter reuse

- Date: 2026-12-19
- Branch: `main`
- [x] Archive the incremental plan before implementation.
- [ ] Add a regression to existing `vm/vm_test.go` for an undefined executable name during a repeat iteration.
- [ ] Verify side effects completed before the error remain visible, while pending repeat iterations and control markers are cleared.
- [ ] Verify the interpreter execution stack is empty and the context's prior execution-stack pointer is restored.
- [ ] Reuse the same interpreter after the failure and verify a subsequent program executes normally.
- [ ] Keep the test in the existing VM test file; no new test file and no production changes unless a defect is demonstrated.
- [ ] Run gofmt and relevant Go tests only if an executable Go environment is available; never claim unrun tests passed.
- [ ] Record CI results and diagnostics; CI failures do not block continued development.
