## Increment 5200 — strengthen cancellable PDF extent sorting tests

- Extended the PDF extent sorting regression coverage beyond the small ordering fixture.
- Added a deterministic 4,096-entry test that cancels after sorting has made progress and verifies the cancellation is observed at the next periodic Context checkpoint.
- Added a 1,024-entry permutation test that verifies ascending physical offsets, preservation of every object number exactly once, and preservation of associated extent metadata.
- Corrected test import grouping in the edited file; gofmt still needs to be run against the exact branch revision.
- **Status: TEST COVERAGE ADDED / GO VALIDATION PENDING.**
- **Code:** render/context_cancel_test.go.
- **Validation:** tests are committed but were not executed in this environment. Run focused tests, the full test suite, and go vet locally.
