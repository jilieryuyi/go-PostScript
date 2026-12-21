# Increment 2067 — closefile terminal error retry

## Scope
Verify the PostScript VM's closefile behavior when the host closer returns an error. The underlying File.Close contract is terminal even on error, while operatorCloseFile preserves its operand unless Close succeeds.

## Work
- [x] Add a regression for a host close error through the PostScript closefile operator.
- [x] Assert the complete operand stack (including an unrelated lower sentinel) is preserved on the first failure.
- [x] Assert the File becomes closed and the host closer is invoked exactly once despite the error.
- [x] Retry closefile and assert the idempotent close succeeds, consumes only the file operand, and does not call the host closer again.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect hosted CI.
- [x] Reuse vm/vm_test.go; no new test file and no production change.

## Implementation
- Regression test commit: 416b5bd5f843860283dc2f094ca7106196b8fdf7.

## Status
Regression coverage committed. Production behavior already implements terminal close and success-only operand consumption; this increment adds the missing end-to-end retry contract. Runtime validation and hosted CI are pending; no test pass is claimed.
