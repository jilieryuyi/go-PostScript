# Increment 3625 — Malformed BOS array-reference conversion metadata

- [x] Add table-driven malformed BinaryArrayReference conversion cases in the existing object/object_test.go.
- [x] Cover negative offsets, negative lengths, and reference lengths that disagree with parser child counts.
- [x] Assert conversion fails with the metadata diagnostic and returns no partial Program.
- [x] Reuse the existing Object module test file; no production changes and no new test file.
- [ ] Await user-reported go test ./... -json -timeout=300s result for the current main revision. Ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
