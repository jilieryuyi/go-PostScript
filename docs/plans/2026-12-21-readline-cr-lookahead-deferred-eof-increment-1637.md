# Increment 1637 — readline CR lookahead with deferred EOF

## Goal
Verify readline's CRLF disambiguation when the underlying reader returns the final non-LF lookahead byte together with io.EOF.

## Regression
A single-read source provides "tail\rZ" and io.EOF together.
- First readline must return "tail" with the terminated flag true and preserve Z via UnreadByte.
- The file must remain open while Z is still pending.
- Second readline must return Z with the terminated flag false, then observe deferred EOF and close the file.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and vmDataAndErrorReader.
- Continue development while CI is queued or failing.
