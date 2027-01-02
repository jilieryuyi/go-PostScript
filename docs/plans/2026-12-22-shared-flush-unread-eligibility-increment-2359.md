# Increment 2359 — Correct shared Flush regression eligibility expectation

## Goal
Fix the failing regression assertion in Increment 2358 without weakening its checks for retained pushback and deferred read-error ordering.

## Finding
The test calls UnreadByte and then performs a non-empty Write. File.write intentionally revokes `canUnread` for every non-empty write, while retaining wrapper pushback on a shared endpoint. Therefore expecting `canUnread == true` after the write and failed Flush was incorrect.

## Changes
- Correct the post-failed-Flush assertion to require the pushed-back byte to remain queued and `canUnread == false`.
- Clarify the failure message: the intervening Write revoked unread eligibility; it did not discard the queued byte.
- Keep the later read-order checks (pushback, deferred error, published output) unchanged.
- No production changes and no new test file.

## Validation
- Reviewed `File.write` and confirmed it sets `canUnread = false` before a non-empty write.
- Go test execution: pending; not run in this GitHub-only workflow.
- CI results intentionally ignored.

## Progress
- Diagnosis and assertion correction: complete.
- Runtime validation: pending.
- Overall: 80%.
