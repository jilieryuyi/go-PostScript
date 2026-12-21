# Increment 1576 — search operator context safety

## Finding
The `search` and `anchoredsearch` operator wrappers delegate to `stringSearch`, which dereferences the execution context and operand stack without validating either. Direct calls with nil or incomplete contexts can panic even though normal registry dispatch performs an outer guard.

## Implementation
- [x] Validate the execution context and operand stack at the shared `stringSearch` helper boundary.
- [x] Add direct-call nil-context and missing-operand-stack regression cases for both operators to existing `vm/vm_test.go`.
- [ ] Verify valid match/no-match semantics and existing stack atomicity tests remain unchanged.
- [ ] Run formatting, focused/full tests, race, fuzz, vet, and hosted CI on final main SHA.

## Acceptance
Both search operators return descriptive errors for nil or incomplete contexts; valid PostScript search behavior remains unchanged. Tests stay consolidated in vm/vm_test.go.
