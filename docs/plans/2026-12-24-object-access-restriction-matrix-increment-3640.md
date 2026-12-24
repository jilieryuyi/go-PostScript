# Increment 3640 — Exhaustive object access restriction transition coverage

- [x] Inspect the shared accessCanRestrict permission predicate and existing array/string permission tests.
- [x] Add a table-driven test for every pair of ReadWrite, ReadOnly, ExecuteOnly, NoAccess, and an out-of-range Access value.
- [x] Verify the predicate's read, write, and execute permission monotonicity independently of composite wrappers.
- [x] Keep the test in the existing object/object_test.go; no new test file.
- [ ] Await user-reported `go test ./... -json -timeout=300s` result; ignore all CI results.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
