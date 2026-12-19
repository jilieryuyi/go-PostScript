# Increment 590 — stop preserves outer Loop across Repeat and inner Loop

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing stop coverage for Loop, Repeat, and Stopped nesting.
- [ ] Add mixed regression: outer Loop → Stopped → Repeat → inner Loop → stop.
- [ ] Verify stop unwinds the nearest Stopped scope and intervening Repeat/inner Loop, but preserves the outer Loop marker and its continuation.
- [ ] Verify pre-stop operand side effects, caught boolean, outer-loop continuation/exit, post-loop execution, and empty execution stack.
- [ ] Keep test in `vm/vm_test.go`; change production code only if regression exposes a defect.
- [ ] Record CI status; CI failure or missing runs does not block development.
- [ ] Local formatting/tests only if actually run; do not claim unrun tests passed.
