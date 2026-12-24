# Increment 3629 — BOS array identity owning-sequence dimension

- [x] Add a regression test with two distinct BOS sequence objects containing array references with identical offsets and lengths.
- [x] Assert that identical reference coordinates in different owning sequences produce distinct runtime Array identities.
- [x] Assert each converted array retains the contents from its own sequence.
- [x] Reuse object/object_test.go; no production change and no new test file.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
