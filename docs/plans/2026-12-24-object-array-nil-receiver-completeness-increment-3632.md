# Increment 3632 — Array nil-receiver operation completeness

- [x] Cover nil Array CanExecute() and assert it returns false.
- [x] Cover nil Array SetAccess() and assert it returns an error.
- [x] Cover nil Array PutRange() and assert it returns an error.
- [x] Keep the regression in object/object_test.go alongside the existing Array nil-receiver tests; no new test file.
- [x] User-reported validation: `go test ./... -json -timeout=300s` — all tests passed.
- **Status: COMPLETE / 100%.**
- CI results are intentionally ignored.
