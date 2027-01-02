# Increment 1868 — shared ReadWrite Flush preserves deferred read-error ordering

## Goal
Ensure a shared ReadWrite file does not lose wrapper pushback or reorder a deferred non-EOF read error when output Flush publishes new readable bytes.

## Scope
- Extend the existing `sharedFlushAppendStream` test fixture with a one-shot data-plus-error read result.
- Add the regression to the existing shared File Flush test section in `object/object_test.go`.
- Verify Flush publishes staged output before returning the pending read error, while preserving wrapper pushback and the exact deferred error.
- Verify Read order is pushed-back byte, deferred error, then newly published bytes; finally Flush reaches stable EOF.
- No new test file and no production changes unless the regression exposes a defect.

## Validation
- [ ] gofmt (not run in this environment)
- [ ] focused shared ReadWrite Flush test (not run in this environment)
- [ ] full `go test ./...`
- [ ] Race
- [ ] configured Fuzz and Vet
- [x] Hosted Go CI #5264 (`50864724756`) created for regression commit `c2fdd7d4`; its `test` job is queued.
- [ ] coverage gates

## Progress
- [x] Regression test and fixture extension prepared in existing test file.
- [ ] Validation and CI acceptance pending.
