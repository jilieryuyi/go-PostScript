# Increment 2070 — Shared ReadWrite interleaving and EOF recovery

## Scope
Exercise a single comparable endpoint used as both the reader and writer, with wrapper pushback, interleaved writes, EOF observation, and post-EOF writes.

## Work
- [x] Read a byte, UnreadByte, then append through the same endpoint.
- [x] Verify pushed-back data remains first and the appended byte follows the existing unread input.
- [x] Observe EOF and verify BytesAvailable reports -1.
- [x] Write after EOF and verify EOF state is invalidated and BytesAvailable reports newly available data.
- [x] Read the appended byte and verify EOF is observed again after it is consumed.
- [x] Reuse vm/vm_test.go; no new test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Regression commit: acd7abe545a94ba98f0052dc0a7c3c407804470a.
- Formatting follow-up: 8290187cb6488e7514d517d9c9585c833a539812.
- No production code change; this increment adds a missing end-to-end state-transition regression.

## Status
Test authoring and plan documentation complete. Runtime validation and hosted CI are pending; no test pass is claimed.
