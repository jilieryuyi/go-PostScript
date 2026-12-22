# Increment 2173 — CR pushback names and failed-close scanner boundary

## Scope
Align CR pushback fixtures with PostScript name syntax and make the token scanner independently reject failed terminal closes.

## Changes
- Change the two fixtures intended to produce literal names from x to /x.
- Add a nil/terminal-close-error preflight at scanFileToken entry.

## Progress
- [x] Update fixtures in vm/vm_test.go.
- [x] Guard scanFileToken against failed terminal Close.
- [ ] Run focused and full Go tests locally; CI ignored.

Status: committed; local verification pending.
