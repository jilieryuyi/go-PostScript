# Increment 3632 — Array nil-receiver operation completeness

- [x] Cover nil Array CanExecute() and assert it returns false.
- [x] Cover nil Array SetAccess() and assert it returns an error.
- [x] Cover nil Array PutRange() and assert it returns an error.
- [x] Keep the regression in object/object_test.go alongside the existing Array nil-receiver tests; no new test file.
- [ ] Await user-reported go test ./... -json -timeout=300s result for this main revision; ignore all CI results.
- **Status: IMPLEMENTED / VALIDATION PENDING / 90%.**
