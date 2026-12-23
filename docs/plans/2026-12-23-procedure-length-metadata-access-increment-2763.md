# Increment 2763 — procedure length metadata across access modes

## Context

The VM's `arrayLength` handles ordinary arrays and strings as public length metadata, and Increment 2761 established the same rule for dictionary length/capacity. The `ProcedureKind` branch was inconsistent: it called `requireProcedureReadable`, so ExecuteOnly and NoAccess procedures could not report their element count even though reading their contents remains restricted.

A procedure is represented as an executable array with shared identity access. Length inspection must validate that its storage is structurally valid without granting element-read access.

## Scope

- Separate procedure storage validation from content-read permission in the `length` path.
- Permit `length` for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess procedures when the procedure storage is valid.
- Preserve read restrictions for `get` and other content-reading operators, and preserve execution restrictions for NoAccess.
- Preserve malformed-procedure rejection when an identity-backed procedure has nil child storage.
- Keep regression coverage in existing `vm/vm_test.go`; no new test file.
- Develop directly on `main`; do not rerun the user's already-completed full suite. Ignore CI.

## Status

- [x] Audited `arrayLength` and found the ProcedureKind-only readability gate.
- [x] Changed procedure length to validate structure with `requireProcedure` while leaving content access checks unchanged.
- [x] Added `TestProcedureLengthMetadataAvailableAcrossAccessModes` for all four access modes, checking length result, unchanged access state, readable get behavior, and atomic rejection for ExecuteOnly/NoAccess.
- [x] Updated the existing NoAccess procedure regression to distinguish public length metadata from blocked content reads and execution.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun it here.
- Production commit: `0a8590b2a1ed7b1300a19cd1d870af9d48f920a1`.
- Test commits: `2dc913400ebf6b13c371f08c1550a29dd1b96d8d`, `5450230b1468f120c82fdaa8f78e0c6ccdf73722`.
- Completion: implementation and regression coverage committed; runtime validation pending (about 90%).

## Constraints

Keep tests in `vm/vm_test.go`. Do not add files beyond this plan document. Ignore CI results.
