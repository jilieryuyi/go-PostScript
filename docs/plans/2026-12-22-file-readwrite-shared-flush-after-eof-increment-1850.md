# Increment 1850 — shared output Flush reopens input after observed EOF

## Goal
Ensure a successful output Flush on a shared ReadWrite endpoint cannot leave a stale read-side EOF hiding bytes newly published by that Flush.

## Finding and fix
- A shared endpoint's Flush may move staged output into its readable side.
- Previously, if EOF had already been latched, the input-drain phase skipped reading after the output Flush, leaving newly published bytes undrained and the old EOF state active.
- After a successful output Flush, clear the shared endpoint's read EOF latch (including deferred EOF) before the input-drain phase.
- If no new data was published, the drain observes EOF again and restores the stable EOF state.

## Tests
- Reuse sharedFlushAppendStream and object/object_test.go.
- Read initial shared data through EOF, then have output Flush publish staged bytes.
- Verify the input-drain phase consumes the newly published bytes and observes EOF again.
- Verify the file remains open and subsequent reads return stable EOF.

## Progress
- [x] Fix shared EOF invalidation after successful output Flush.
- [x] Add regression for staged bytes published after EOF.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI.

Status: implementation committed; validation pending.
