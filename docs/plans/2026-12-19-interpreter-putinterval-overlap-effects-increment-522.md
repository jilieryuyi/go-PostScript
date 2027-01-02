# Increment 522 — Overlapping putinterval views and failure effects

## Goal
Verify overlapping array/string views are copied safely by `putinterval`, and successful writes remain visible after a later execution error.

## Checklist
- [x] Inspect `operatorPutInterval` and composite `PutRange` implementations.
- [x] Add overlapping array-view coverage to existing `vm/vm_test.go`.
- [x] Add overlapping string-view coverage to existing `vm/vm_test.go`.
- [x] Follow each successful `putinterval` with a sentinel operator failure and assert the backing object contents.
- [x] Keep tests grouped in the existing VM test file; no new test file.
- [x] No production change.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome: Runner Diagnostic Run 50416125831 and Go CI Run 50416125735 failed; job records expose `steps=null`. Root cause unknown.

## Findings
- Array and string `PutRange` copy input into the destination after validation; this supports overlapping views because the source values/bytes are detached before the write.
- `operatorPutInterval` validates destination access, source readability, and bounds before mutation; after a successful mutation it consumes its three operands.
- A later unrelated operator failure does not undo the backing composite object's successful write.

## Implementation
- Added `TestExecutePutIntervalOverlappingViewsSurviveLaterOperatorFailure` with overlapping array and string view cases.
- Source commit: `4ac998ca793c1ed427aaaba1f556bfce9ee2934a`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: Runner Diagnostic Run 50416125831 and Go CI Run 50416125735 both failed; job steps were unavailable (`steps=null`). Root cause unknown; CI failure does not block further development.
