# Increment 1759 — Preserve nested Close error identity

## Goal
Verify that File.Close preserves both independently wrapped endpoint error chains when Flush and Close both fail.

## Regression
- Writer Flush returns a contextual `%w` wrapper around a flush root cause.
- Underlying Closer returns a separate contextual `%w` wrapper around a close root cause.
- Verify `errors.Is` identifies both root causes through the combined result.
- Verify both contextual wrapper messages remain visible, both operations run once, and repeated Close is a no-op.
- Keep the test in object/object_test.go.

## Status
- [x] Existing implementation reviewed; no production defect identified.
- [x] Regression test committed.
- [x] Plan, status, and log updated.
- [ ] Local and hosted validation pending.
