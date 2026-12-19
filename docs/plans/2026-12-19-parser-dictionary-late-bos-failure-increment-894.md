# Increment 894 — Dictionary late BOS failure and Resolver side effects

- [x] Re-read current `main`, Parser state/cache implementation, and related regressions.
- [x] Archive this plan before implementation.
- [ ] Add a dictionary-level regression where the first BOS operand resolves a Type 3 name and a later BOS operand is malformed.
- [ ] Assert the earlier Resolver side effect occurs once, while malformed BOS preflight invokes no additional callback.
- [ ] Assert Program remains nil, the error points to the failing BOS token, and dictionary cursor/depth roll back.
- [ ] Call Parse repeatedly and assert cached error identity and no repeated Resolver side effects.
- [ ] Keep the test in `parser/parser_test.go`.
- [ ] Update this plan, status, total plan, and development log.
- [ ] Inspect CI; missing runs must not block progress.
- [ ] Do not claim gofmt/tests ran without a runtime.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
