# Increment 3628 — BOS array identity cache key dimensions

- [x] Add a regression test for two references in one BOS sequence with distinct offsets and equal lengths.
- [x] Add a regression test for references with the same offset and distinct lengths.
- [x] Assert all distinct references receive distinct runtime Array identities and retain their own contents.
- [x] Reuse object/object_test.go; no production change and no new test file.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
