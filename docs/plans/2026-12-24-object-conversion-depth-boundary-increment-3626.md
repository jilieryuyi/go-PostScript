# Increment 3626 — Object conversion depth boundary

- [x] Add an exact-boundary test proving a nested composite at maxConversionDepth is accepted.
- [x] Add an adjacent over-boundary test proving maxConversionDepth + 1 is rejected with the depth diagnostic and nil Program.
- [x] Keep coverage in the existing object/object_test.go; no new test file and no production change.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
