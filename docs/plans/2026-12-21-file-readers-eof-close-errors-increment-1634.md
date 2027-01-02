# Increment 1634 — EOF close-error coverage across file readers

## Goal
Complete the EOF-triggered implicit-close error contract across all input operators.

## Changes
Extend the existing VM test group to cover readstring, readhexstring, readline, and file-form token. Each test uses an empty input and a host closer returning a sentinel error.

## Assertions
- The operator returns an error discoverable through errors.Is.
- The file is terminally closed and the host closer runs exactly once.
- The operand stack is unchanged.
- Destination strings remain unchanged when applicable.

## Validation
- [ ] Targeted VM regression.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and existing helpers; do not add a dedicated test file.
- Continue development while hosted CI is queued or failing.
