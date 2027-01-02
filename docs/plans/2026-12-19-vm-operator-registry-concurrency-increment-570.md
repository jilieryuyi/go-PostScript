# Increment 570 — operator registry concurrency safety

- Date: 2026-12-19
- Branch: `main`
- [x] Audit concurrent access to the OperatorRegistry map.
- [x] Add an RWMutex protecting registration, membership checks, name enumeration, and operator lookup.
- [x] Copy the selected OperatorFunc under a read lock and release the lock before invoking extension code, allowing callbacks to register additional operators without deadlock.
- [x] Add concurrent registration/Names/Has regression coverage in `vm/vm_test.go`.
- [x] Add a callback re-registration regression test proving Execute does not retain the registry lock while running extension code.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50428969256` and Runner Diagnostic `50428969243` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available.
