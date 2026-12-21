# Increment 2012 — Dictionary copy access-precedence audit

## Scope
Verify VM operator-level access error precedence for Dictionary copy, building on existing object-layer and VM coverage for capacity, aliases, self-copy, malformed keys, cycles, and retry behavior.

## Added cases
- ReadOnly destination combined with NoAccess source: destination write denial must be reported first.
- ExecuteOnly source combined with a full ReadWrite destination: source read denial must be reported before capacity exhaustion.

## Acceptance
- [x] Error text identifies the expected first failing condition.
- [x] Complete operand stack is preserved on failure.
- [x] Readable destination entries remain unchanged.
- [x] Reuse vm/vm_test.go; no production change or extra test file.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result.

## Status
Regression coverage committed; validation pending. Local Go execution has not been performed.
