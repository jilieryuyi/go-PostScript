# Increment 2092 — combined closefile errors preserve closed-file invariants

## Scope
Strengthen the existing VM regression for simultaneous Flush and underlying Close failures.

## Changes
- Extend `TestCloseFileOperatorPreservesFlushAndCloseErrors` in `vm/vm_test.go`; do not add a duplicate test.
- Preserve a lower stack sentinel and verify the complete stack is unchanged after both errors.
- Verify `errors.Is` still discovers both the Flush and Close errors.
- Verify post-close `Read`, `Write`, `Flush`, and `UnreadByte` all reject access to the terminally closed file.
- Retry `closefile`; verify only the file operand is consumed, the sentinel remains, and Flush/Close are not repeated.
- No production change or new test file.

## Validation
- [x] Regression assertions authored.
- [ ] Focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI terminal validation pending.
- Source commit: `6aee49928919c40071b42906c6f0c6f9e5f25304`.

## Status
Regression authoring complete; runtime and hosted CI validation pending.
