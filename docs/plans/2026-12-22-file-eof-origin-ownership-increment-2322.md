# Increment 2322 — File EOF-origin ownership contract

## Goal
Verify first-observer ownership and lifecycle behavior of the public EOF-origin markers.

## Findings
Static audit found MarkEOFOrigin() had no direct test coverage. MarkDataEOFOrigin() had only indirect/limited coverage, so its first-writer-wins interaction with MarkEOFOrigin() was not explicitly asserted.

## Changes
- Extend TestFileReadDataAndEOFState with an EOF-origin subtest.
- Exercise MarkEOFOrigin after EOF is observed; empty labels are no-ops and later labels cannot replace the first owner.
- Exercise MarkDataEOFOrigin while data-bearing EOF is deferred; later data-origin and general-origin marks cannot replace the first owner.
- Verify DataEOFOrigin is cleared from public observation after Close.
- Verify nil receiver marker calls are safe and DataEOFOrigin remains empty.
- Reuse object/object_test.go; no production changes and no new test file.

## Validation
- [x] Regression assertions added and statically reviewed.
- [ ] Run focused File tests, object package tests, and full Go suite locally.
- CI results are intentionally ignored per repository workflow.
