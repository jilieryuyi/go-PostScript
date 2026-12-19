# Increment 704 — BOS multi-root late-failure atomicity fuzz

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Strengthen coverage of BOS materialization when a declared root list contains a variable-length valid prefix followed by a malformed root. Existing table tests cover a single valid root followed by one malformed integer; this increment broadens the prefix length and malformed record classes while checking that no partial Program escapes.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go`; do not create another test file.
- [ ] Vary the count and values of valid declared roots preceding the malformed root.
- [ ] Vary deterministic malformed record classes and assert exact SyntaxError message and token position.
- [ ] Verify Parse returns nil Program, does not consume the BOS token, restores depth, and caches the same error on repeated Parse.
- [ ] Verify the caller-owned sequence remains unchanged and no partial root list is observable.
- [ ] Update plan, development plan, status, and log with implementation and validation separated.
- [ ] Do not claim formatting, Go tests, fuzz, race, vet, or coverage passed unless actually run.

## Scope
No production changes unless this test exposes a reproducible defect. Existing parser test module remains consolidated in `parser/parser_test.go`.
