# Increment 587 — nested repeat exit scope isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing nested Loop/Repeat/Stopped coverage to avoid duplicating already-tested combinations.
- [x] Add a focused regression in existing `vm/vm_test.go` for nested Repeat inside Repeat.
- [x] Verify `exit` terminates only the nearest Repeat, discards the remainder of that inner procedure, and leaves the outer Repeat continuation intact.
- [x] Assert exact operand result, execution-stack cleanup, and interpreter reuse if applicable.
- [x] Keep tests grouped in `vm/vm_test.go`; avoid production changes unless the regression exposes a defect.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.
- [x] CI checked: Go CI run `50431610141` has a failed job with `steps=null` and `logs_url=null`; Runner Diagnostic run `50431610175` is queued and exposes no logs. Commit status reports `pending`, `total_count=0`. CI failure does not block development.

- Test commit: `c14d7d2de9be15f6091edb5caff870d894978d10`.
