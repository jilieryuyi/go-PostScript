# Increment 894 — Dictionary late BOS failure and Resolver side effects

- [x] Re-read current `main`, Parser state/cache implementation, and related regressions.
- [x] Archive this plan before implementation.
- [x] Added a dictionary-level regression where the first BOS operand resolves a Type 3 name and a later BOS operand is malformed.
- [x] Asserted the earlier Resolver side effect occurs once and malformed BOS preflight invokes no additional callback.
- [x] Asserted Program is nil, error points to the failing BOS token, and dictionary cursor/depth roll back.
- [x] Called Parse repeatedly and asserted cached error identity and no repeated Resolver side effects.
- [x] Kept the regression in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [x] Inspected push workflow lookup; no workflow runs were returned.
- [ ] Do not claim gofmt/tests ran without a runtime.

## Completion
Implementation: regression committed. Runtime validation: pending. CI: no workflow runs returned.
