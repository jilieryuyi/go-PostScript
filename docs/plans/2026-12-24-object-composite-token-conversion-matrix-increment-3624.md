# Increment 3624 — Composite parser-node token conversion matrix

- [x] Extend the existing `object/object_test.go` conversion tests with valid Array, Binary Object Sequence Array, Homogeneous Number Array, Procedure, and Dictionary node/token combinations.
- [x] Assert composite object kinds, child counts, source spans, and procedure identity semantics.
- [x] Add negative cases for every composite node kind paired with an incompatible token kind; assert conversion fails without returning a partial Program.
- [x] Keep all tests in the existing object module test file; no production changes and no new test file.
- [ ] Await user-reported full `go test ./... -json -timeout=300s` result; mark VERIFIED only after a clean run against the current main revision. Ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
