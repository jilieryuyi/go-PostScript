# Increment 3630 — Array slice aliasing and capacity isolation

- [x] Add a regression test proving writes through an Array slice view update the corresponding parent element.
- [x] Assert the slice view capacity is clipped to its length, preventing append from overwriting elements beyond the view.
- [x] Verify appending to the view does not change the parent array length or trailing element.
- [x] Reuse object/dictionary_test.go; no production change and no new test file.
- [ ] Await user-reported full go test ./... -json -timeout=300s result for this main revision; ignore CI.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
