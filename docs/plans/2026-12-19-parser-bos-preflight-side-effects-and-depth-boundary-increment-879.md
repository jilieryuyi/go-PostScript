# Increment 879 — malformed nested BOS preflight and depth boundaries

- [x] Inspect current `main` and confirm Increment 878 is committed.
- [x] Archive this plan before implementation.
- [ ] Add a malformed-later-record regression: an earlier valid encoded system name must not invoke the Resolver if a later nested BOS object is malformed.
- [ ] Assert the precise syntax error, unchanged parser cursor/depth, and repeatable failure state.
- [ ] Add a nested BOS array depth-boundary regression at the configured maximum and one level beyond it.
- [ ] Assert cycle/depth handling cannot bypass the configured nesting limit.
- [ ] Keep all tests in the existing `parser/parser_test.go` BOS section.
- [ ] Update the plan, development status, and log; record runtime and CI state honestly.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
