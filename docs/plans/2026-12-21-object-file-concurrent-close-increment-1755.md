# Increment 1755 — Concurrent Close idempotence

## Goal
Verify concurrent callers cannot close the same underlying file endpoint more than once.

## Regression coverage
- Use a blocking closer to hold the first Close while a second caller attempts Close.
- Release the closer and verify both calls return nil.
- Verify the underlying closer is called exactly once and the File remains closed.
- Keep coverage in object/object_test.go.

## Acceptance
- [x] Regression test committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression test committed; execution validation pending.
