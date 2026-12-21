# Increment 1635 — bytesavailable with unread byte after deferred EOF

## Goal
Validate the PostScript bytesavailable contract when a reader returns data and io.EOF together and a stream operator pushes the delivered byte back.

## Changes
Add one grouped VM regression in vm/vm_test.go using the existing vmDataAndErrorReader helper.

## Assertions
- The first read delivers the data byte while deferring io.EOF.
- UnreadByte makes that byte available again.
- bytesavailable reports 1 even though EOF has already been observed.
- After consuming the pushed-back byte, the deferred EOF is surfaced and bytesavailable reports -1.

## Validation
- [ ] Targeted VM regression.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on main.
- Reuse vm/vm_test.go and existing helpers; no dedicated test file.
- Continue development while CI is queued or failing.
