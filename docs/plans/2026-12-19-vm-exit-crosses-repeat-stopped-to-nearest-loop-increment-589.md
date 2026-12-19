# Increment 589 — exit crosses Repeat and Stopped to nearest Loop

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing exit/stop tests and execution-marker removal semantics.
- [x] Add one mixed nesting regression for outer Loop → Stopped → Repeat → inner Loop → exit.
- [x] Verify exit removes only the nearest inner Loop scope, preserving the enclosing Repeat iteration and Stopped scope.
- [x] Verify repeat continuation, normal Stopped completion, outer Loop continuation/exit, operand order, and empty execution stack.
- [x] Keep the regression in `vm/vm_test.go`; change production code only if a real defect is exposed.
- [x] CI checked after test commit: no workflow runs were visible; commit status `pending`, `total_count=0`.
- [ ] Local gofmt and Go tests were not executed; no test pass is claimed.

- Test commit: `61f47bb7317e7c7bfdebd15b31d9833b4561d307`.
