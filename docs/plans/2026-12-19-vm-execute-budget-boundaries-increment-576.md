# Increment 576 — operator execution budget and validation boundaries

- Date: 2026-12-19
- Branch: `main`
- [x] Verified unknown operators do not invoke callbacks or consume execution steps.
- [x] Verified exhausted budgets reject execution without incrementing steps or invoking callbacks.
- [x] Verified nil operand stacks are rejected before budget consumption.
- [x] Verified successful callbacks consume exactly one step and update remaining budget.
- [x] Verified callback errors consume one step and subsequent execution respects the exhausted budget.
- [x] Covered nil execution context and nil registry receiver errors.
- [x] Kept all tests grouped in vm/vm_test.go.
- [ ] Local gofmt, go test ./vm, go test ./..., and go test -race ./vm not executed through this GitHub connection; no pass claimed.
- [ ] CI outcome pending.
- Implementation commit: `63da2cb8f4218836bbbb3ef6654f271629553e67`.
