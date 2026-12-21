# Increment 1748 — shared partial-write Close error aggregation

## Goal
Cover the combined failure path when a shared endpoint accepts only a prefix of a Write, then reports both Flush and Close errors during File.Close.

## Tasks
- [ ] Add a focused subtest to the existing TestFileCloseFlushesOutputBeforeClosingResource group.
- [ ] Verify the partial Write returns the accepted prefix and original write error.
- [ ] Verify Close publishes accepted bytes, attempts endpoint Close despite Flush failure, and returns both Flush and Close errors discoverable with errors.Is.
- [ ] Verify terminal state and repeated Close do not retry Flush or endpoint Close.
- [ ] Update development plan, status, and log.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and fix evidenced failures.

## Constraints
- Directly on main; reuse object/object_test.go and sharedFlushAppendStream.
- No new test files; no production changes unless a regression exposes a defect.

## Acceptance
The three independent errors (Write, Flush, Close) remain observable at their respective call boundaries; Close aggregates Flush and Close errors, still closes once, and remains idempotent.
