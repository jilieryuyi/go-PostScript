# Increment 2151 — TERMINAL READER EOF / NESTED BUDGET ISOLATION

Date: 2026-12-22
Branch: main

## Scope

Fix retry semantics for string readers after EOF close failures and prevent a handled nested budget exhaustion from being misreported as execution-budget corruption in an enclosing context.

## Checklist

- [x] Treat already-closed readable files as terminal EOF in read, readline, readstring, readhexstring, and token access checks.
- [x] Preserve write-only access rejection; closed files without read permission remain invalid.
- [x] Keep nested budget exhaustion isolated from enclosing callback integrity validation while restoring the captured budget value.
- [x] Reuse existing regressions in vm/vm_test.go; do not add test files.
- [ ] Run focused reader and nested-budget tests locally.
- [ ] Run go test ./... -count=1 -v -timeout 10s locally.
- [x] Ignore CI as requested.

## Validation

Remote GitHub edits cannot execute the Go test suite. Local focused/full test execution remains pending.


## Follow-up — Increment 2152

- [x] Keep readstring and readhexstring files open when EOF terminates a partial string read; these operators do not own file lifecycle.
- [x] Preserve existing EOF-close behavior for read/readline and other stream operators.
- [x] Reuse existing VM tests in vm/vm_test.go.
- [ ] Focused and full Go test execution pending locally.
