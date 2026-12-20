# Increment 1304 — Typed-nil pointer public API containment

- Date: 2026-12-20
- Branch: main
- Workstream: PS-002 — Resolver and BOS failure boundaries
- Status: implementation committed; validation pending

## Scope
Verify the typed-nil pointer Resolver behavior end to end through the public source parsing API, not only the internal resolver helper.

## Tasks
- [x] Correct typed-nil helper placement so the Resolver contract test doc comment remains attached to its function.
- [x] Construct a valid BOS Type 3 source record.
- [x] Call ParseSourceWithSystemNameResolver with an interface-wrapped nil pointer implementation.
- [x] Assert panic containment as *ResolverPanicError and absence of a partial Program.
- [x] Keep tests grouped in parser/parser_test.go.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run full tests, race, vet, fuzz, and lexer/parser coverage.
- [ ] Confirm CI execution and repair demonstrated failures.

## Validation honesty
No local Go execution is available through the GitHub repository connector. No test or coverage pass is claimed until CI reports an executed result.

## Acceptance criteria
- The typed-nil pointer interface is non-nil and its method panics when invoked.
- The public source API returns a *ResolverPanicError and nil Program.
- Existing Resolver test documentation is correctly attached to its test function.
- No additional Parser test file is created.
