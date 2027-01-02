# Increment 2063 — bytesavailable write-only access regression

## Scope
Audit bytesavailable, flushfile, and closefile file-state behavior; close a missing access-mode regression in bytesavailable without changing established flush/close semantics.

## Work and acceptance
- [x] Audit bytesavailable closed-file, EOF, pending-byte, and unknown-reader behavior.
- [x] Audit flushfile input draining/output flushing and operand preservation on errors.
- [x] Audit closefile terminal close/error/retry semantics.
- [x] Add a write-only file case to bytesavailable invalid-file atomicity coverage.
- [x] Reuse the existing TestBytesAvailableOperatorRejectsInvalidFilesAtomically group in vm/vm_test.go.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect hosted CI.

## Findings
`bytesavailable` delegates to `File.BytesAvailable`, which rejects closed and non-readable files while preserving the operand because replacement occurs only after a successful count. `flushfile` and `closefile` already preserve their file operand on returned errors; closefile intentionally leaves a terminally closed file available for an idempotent retry. No production behavior change was justified in this increment.

## Changes
Regression test: 57d0cbbf717ed29569254e06dcfc6912eb1b843a.

## Status
Audit and regression coverage implemented. Runtime validation and hosted CI result pending; no test pass is claimed.
