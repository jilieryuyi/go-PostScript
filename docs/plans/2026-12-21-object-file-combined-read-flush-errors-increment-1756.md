# Increment 1756 — Preserve input errors across output Flush failures

## Goal
Ensure a failed output Flush on a ReadWrite File does not discard pending input bytes or a deferred Reader error.

## Regression coverage
- Script the Reader to return data together with a deferred non-EOF error, followed by remaining bytes and EOF.
- Make the Writer's first Flush fail.
- Verify the input byte and deferred error remain observable.
- Retry Flush after observing the deferred error and verify the remaining input is drained and EOF is stable.
- Keep coverage in object/object_test.go.

## Acceptance
- [x] Regression test committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression test committed; execution validation pending.
