# Increment 1757 — Serialize Flush with ReadWrite operations

## Goal
Verify a ReadWrite File's Flush critical section excludes concurrent Write operations until output flush and input drain have completed.

## Regression coverage
- Use a writer whose Flush blocks after recording its start.
- Start a concurrent Write while Flush holds the File mutex.
- Release Flush and assert the event order is flush-start, flush-end, write.
- Verify Flush drained the reader and a subsequent Read reports EOF.
- Keep coverage in object/object_test.go.

## Acceptance
- [x] Regression test committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression test committed; execution validation pending.
