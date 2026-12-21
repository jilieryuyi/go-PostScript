# Increment 1960 — Procedure payload validation

## Scope
Reject malformed ProcedureKind objects with absent inline child storage rather than silently executing them as empty procedures.

## Changes
- Treat non-nil Children (including a valid empty slice) as the procedure body representation.
- Return a clear VM error for ProcedureKind values with nil Children.
- Verify execution cleanup, guard release, and interpreter reuse after the malformed procedure is encountered through dictionary name resolution.
- Keep the regression test in vm/vm_test.go.

## Acceptance / progress
- [x] Audit object conversion: converted procedures initialize Children even when empty.
- [x] Reject absent procedure body storage without changing valid empty procedure behavior.
- [x] Add dictionary-dispatch regression coverage.
- [x] Reuse existing VM test file; no new test file.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI acceptance and repair of reported failures.

## Status
Implementation committed to main. CI validation pending; local Go test execution is not claimed.
