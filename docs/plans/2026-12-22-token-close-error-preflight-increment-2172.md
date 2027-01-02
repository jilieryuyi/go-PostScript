# Increment 2172 — Token failed-close retry preflight

## Scope
Ensure file token retries explicitly reject a file whose terminal EOF Close failed, before capability checks or scanning.

## Changes
- operatorFileToken checks IsClosed and CloseError before the CanRead path.
- Ordinary terminal close behavior remains unchanged.
- Current main tests already expect unquoted `x` to be executable NameKind in both mixed read/token orders, and require token retry after failed Close to return a closed-file error.

## Progress
- [x] Add token preflight check.
- [x] Confirm existing regression assertions are already present in vm/vm_test.go.
- [ ] Run focused and full Go tests from a worktree synced to main.

Status: code and plan committed; local test execution pending. CI ignored.
