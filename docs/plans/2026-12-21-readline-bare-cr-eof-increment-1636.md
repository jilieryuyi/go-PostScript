# Increment 1636 — readline bare CR at EOF

## Goal
Lock down the CR line-terminator edge case when CR is the final byte and the operator probes for a possible LF.

## Regression
The test uses a stream containing "tail" followed by a bare CR. It verifies that readline returns "tail", reports a line terminator, and finalizes the file when the CRLF lookahead observes EOF.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go; no per-case test file.
- Continue development while CI is queued or failing.
