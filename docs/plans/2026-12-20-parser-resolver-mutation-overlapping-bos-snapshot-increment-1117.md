# Increment 1117 — Resolver mutation isolation across overlapping BOS tables

## Goal
Cover the combined case where two distinct BOS token payloads expose overlapping views of one caller-owned `[]lexer.BinaryObject` backing array, and a Resolver callback for the first BOS mutates a record visible through the second BOS view. The second BOS must still materialize from the immutable parser snapshot.

## Scope
- Add one focused regression to existing `parser/parser_test.go`.
- Use distinct BOS sequence structs with overlapping object-slice capacity regions and valid one-root payloads.
- Mutate only caller-owned backing from the first BOS Resolver callback.
- Assert the parser snapshot retains overlap topology, caller storage is detached, and the later BOS AST reflects its original snapshotted record.
- No production changes unless the regression exposes a defect.

## Checklist
- [x] Refresh main records, parser implementation, and adjacent clone/overlap/Resolver-mutation tests.
- [x] Identify missing combined scenario: Resolver mutation of caller-owned record shared by overlapping BOS table views across separate tokens.
- [x] Archive plan before implementation.
- [x] Add focused test to `parser/parser_test.go`.
- [x] Verify first Resolver mutation cannot alter the second BOS snapshot or AST.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; no tests may be marked passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Previous increment test commit: `4f8218f6af956eaa9fb5d32383b135348f68ba22`.
- Previous Go CI run `50533102928` (#3223) pending with no jobs; Runner Diagnostic `50533102934` (#2837) queued without steps/log URL.
- No actual test execution evidence was available for Increment 1116.

## Implementation
- Added `TestParserResolverMutationOfCallerOverlappingBOSTablesDoesNotChangeLaterSnapshot` to existing `parser/parser_test.go`.
- Two distinct BOS sequence structs expose overlapping views of one caller-owned object backing slice; the first view has a capacity tail that overlaps the second view's visible record.
- The first BOS Resolver mutates that caller-owned overlapping record. The test asserts parser snapshot overlap identity is preserved while detached from caller storage, and the second BOS still materializes the original integer value.
- Also verifies Resolver call count, AST shape, Parser completion state, and cached Program identity.
- Test commit: `652c64c78a9afcb90627c5de59bdbcc69e1afa84`.
- No production changes and no new test file.
## CI observation
- Go CI run `50533364826` (#3224): pending with an empty Jobs list.
- Runner Diagnostic run `50533364842` (#2838): queued; validation job `155924661102` has no steps/log URL.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
