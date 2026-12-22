# Increment 2594 — Repeated shared writer Flush errors with deferred EOF pushback

## Goal
Verify consecutive shared writer Flush failures preserve a queued pushback byte and the reopened EOF epoch after the first failure has invalidated a deferred data-bearing EOF.

## Checklist
- [x] Reuse the existing shared writer Flush error subtest in object/object_test.go.
- [x] After the first writer Flush failure, perform a second consecutive failing Flush before consuming pushback.
- [x] Assert the second failure does not issue another host read, consume/reorder pushback, restore deferred EOF, or close the file.
- [x] Assert pushback unread eligibility and coalescing remain armed, while EOF ownership remains cleared.
- [x] Keep the change in the existing test file; no new fixture, test file, or production change.
- [x] Update root/docs development plan, log, and status.
- [ ] Run focused Object tests and full go test ./... -count=1 -v -timeout 10s locally; execution pending because the connected GitHub interface has no local Go shell. CI results ignored.

## Status
Static audit and regression update complete; runtime verification pending.
- Follow-up assertion correction: successful retry now expects three writer Flush calls (two failures plus the successful retry); underlying read count remains two. Commit: d5d3fe80ed1b58f54f1e90b43765b2a43b06add3.
