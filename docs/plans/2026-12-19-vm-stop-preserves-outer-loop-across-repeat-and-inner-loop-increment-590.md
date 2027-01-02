# Increment 590 — stop preserves outer Loop across Repeat and inner Loop

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing stop coverage for Loop, Repeat, and Stopped nesting.
- [x] Add mixed regression: outer Loop → Stopped → Repeat → inner Loop → stop.
- [x] Verify stop unwinds the nearest Stopped scope and intervening Repeat/inner Loop, but preserves the outer Loop marker and its continuation.
- [x] Verify pre-stop operand side effects, caught boolean, outer-loop continuation/exit, post-loop execution, and empty execution stack.
- [x] Keep test in `vm/vm_test.go`; change production code only if regression exposes a defect.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.

- Test commit: `df0b4852abac7278b85a3e247669081d9a3a1ede`.
