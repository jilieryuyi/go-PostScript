# Increment 2057 — nested getinterval access parity

## Scope
Compare nested VM `getinterval` behavior for managed arrays and strings, especially inherited ReadOnly permissions and backing-alias visibility.

## Work and acceptance
- [ ] ReadOnly array nested intervals remain ReadOnly and readable.
- [ ] ReadOnly string nested intervals remain ReadOnly and readable.
- [ ] Nested intervals share restrictions with their parent and backing aliases; attempted writes are rejected.
- [ ] ExecuteOnly/NoAccess parents reject nested interval creation without consuming operands for both composite types.
- [ ] Group tests in `vm/vm_test.go`; do not add a test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Inspect hosted CI and repair failures; queued CI does not stop later increments.

## Rationale
Managed arrays and strings have separate slice implementations. A paired VM-level regression protects parity in access inheritance, readability, and failure atomicity.

## Status
Planned on `main`; implementation and validation pending.
