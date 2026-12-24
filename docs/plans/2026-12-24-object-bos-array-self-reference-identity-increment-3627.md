# Increment 3627 — BOS array self-reference identity

- [x] Add a regression test for a BOS array whose sole child is a cycle-closing reference to itself.
- [x] Assert the cycle-closing leaf resolves to the exact registered runtime Array identity.
- [x] Reuse object/object_test.go; no production changes and no new test file.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
