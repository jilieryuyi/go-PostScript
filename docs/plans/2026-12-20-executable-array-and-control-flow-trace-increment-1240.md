# Increment 1240 — Executable-array dispatch and nested control-flow semantic trace

Date: 2026-12-20
Branch: `main`

## Fresh evidence
- `main` HEAD before this increment: `adadece805b18534a70a5ea46d4a6bcbaa74ef76`.
- CI #3350 (`50558474018`) remains queued and targets `63cc0286c9a0c0da7512925d938fed2140722703`; the later documentation commits have not triggered a newer run in the observed Actions list.
- Re-read Race log: VM failures include invalid-array operand consumption, array/procedure result 5815 vs 5812, executable-array `exec` undefined, nested Loop/Repeat/Stopped operand type errors, Stopped pending depth 3 vs 2, and mixed-scope budget accumulator 2 vs 1.
- Audited `scheduleObject`: executable arrays backed by `*object.Array` expand a detached snapshot from `ExecutableValues()`; `exec` is registered by `NewStandardOperatorRegistry`. The remaining undefined-name symptom therefore requires inspection of the failing test's registry/dictionary setup, not a blind change to array expansion.
- Audited marker scheduling: scope marker is pushed before reversed body; marker completion reschedules Repeat/Loop and returns false for normally completed Stopped; `stop` removes through nearest Stopped marker and pushes true; `exit` removes through nearest Loop/Repeat marker.

## Tasks
- [x] Recheck Actions run state and main branch head.
- [x] Re-extract complete VM Race failure messages.
- [x] Verify executable-array snapshot path and standard `exec` registration.
- [x] Verify control-marker completion and removal semantics.
- [ ] Trace invalid-array operand consumption and array/procedure order regression to their exact test setup and source path.
- [ ] Trace `exec` undefined-name failure to dictionary initialization / custom registry setup.
- [ ] Build minimal deterministic reproductions for nested Loop/Repeat/Stopped failures before changing runtime behavior or expected values.
- [ ] Implement only fixes supported by reproductions, keeping regressions in `vm/vm_test.go`.
- [ ] Obtain a fresh CI run on the current code; inspect full ordinary, race, coverage, fuzz, and vet results.
- [ ] Restore Parser coverage and target 100.0% Lexer/Parser coverage.

## Test organization
Continue consolidating all VM tests in `vm/vm_test.go`; do not add test files for individual cases.

## Status
This increment records the next narrow investigation targets. No source/runtime changes are made without a reproducer proving the defect. CI #3350 remains queued; no pass is claimed.
