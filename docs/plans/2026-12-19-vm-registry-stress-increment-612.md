# Increment 612 — concurrent registry stress and callback error isolation

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: stress concurrent distinct-name registration, registry observation, and execution while callbacks return ordinary errors; verify callback failures do not corrupt registry state or prevent subsequent successful dispatch.
- Existing coverage reviewed: prior increments cover duplicate registration, concurrent readers, nested callbacks, panic recovery, zero-value initialization, and basic callback errors. This increment focuses on sustained overlap and per-call failure isolation.
- Test placement: extend `vm/vm_test.go`; no new test file.
- Acceptance criteria:
  - [ ] Concurrent workers repeatedly register distinct names while all workers observe the shared registry.
  - [ ] Each worker executes its own callback using a private ExecutionContext (avoid concurrent mutation of one context).
  - [ ] Ordinary callback errors preserve errors.Is identity and consume exactly one step.
  - [ ] A later successful execution on the same context succeeds when budget remains.
  - [ ] Final registry enumeration is sorted, unique, and contains every registration.
  - [ ] Run formatting/tests where possible; report accurately and record CI separately.
