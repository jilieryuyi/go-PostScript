# Increment 1973 — Procedure access operator payload validation

## Scope
Make procedure access mutation and access-introspection operators reject malformed identity-bearing procedure payloads consistently with the existing VM procedure validation contract.

## Findings and changes
- `readonly`, `executeonly`, and `noaccess` previously changed an Identity without validating that an identity-bearing procedure had child storage.
- `xcheck`, `rcheck`, and `wcheck` previously reported attributes for malformed procedures instead of rejecting them.
- Reuse `requireProcedure` at each operator boundary. Errors preserve the operand stack and do not mutate access metadata.
- Keep all regressions in the existing `vm/vm_test.go`; no new test file.

## Progress
- [x] Audit procedure access mutation and introspection operator paths.
- [x] Validate payload before readonly/executeonly/noaccess changes.
- [x] Validate payload before xcheck/rcheck/wcheck results are produced.
- [x] Add grouped malformed-payload atomicity coverage for all six operators.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Local Go execution is not available through the connected GitHub repository interface; no local test pass is claimed.
- Hosted Go CI is triggered by the source commit. Check job logs and repair concrete failures; queued status is not a pass.
