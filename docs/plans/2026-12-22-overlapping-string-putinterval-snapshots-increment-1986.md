# Increment 1986 — Overlapping String putinterval snapshots

## Audit
`String.PutRange` validates destination writability and bounds before copying. Go's `copy` handles overlapping slices safely. The VM's String `putinterval` path obtains source bytes via `Bytes`, which returns a detached snapshot, then writes the destination range.

## Regression coverage
- VM-level `putinterval` with overlapping source/destination String views shifting right.
- VM-level `putinterval` shifting left.
- Same-range replacement.
- Assert exact resulting shared backing bytes and successful operand stack consumption.
- Tests remain grouped in `vm/vm_test.go`; no new file and no production code change.

## Progress
- [x] Audit String.PutRange and VM putinterval snapshot behavior.
- [x] Add overlapping right-shift, left-shift, and same-range VM tests.
- [x] Update development plan, status, and log.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `917e86db8a667ea2e795cbd14c8ba4f1fe1087b7`.

## Validation
No local Go validation was executed in this workflow. CI must validate the final test source commit; no passing result is claimed.
