# Increment 1334 — Parser EOF cursor assertion follow-up

Date: 2026-12-20
Target branch: `main`
Base: `df8564375da00a6db0c5b0604d4d7ca5d81992c7`

## Plan and result

- [x] Re-inspect the exact test function after Increment 1333.
- [x] Correct the remaining transitive-overlapping-BOS test cursor assertion from 3 to 4: three root tokens plus the terminal EOF token are consumed by successful Parse.
- [x] Keep the change in the existing `parser/parser_test.go`; do not add a test file.
- [ ] Validate focused Parser tests and full CI on this source commit. Latest CI was queued without a runner at the time of this update.

No Go test pass is claimed. This follow-up corrects an incomplete assertion edit in Increment 1333.
