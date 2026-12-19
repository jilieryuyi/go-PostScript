# Increment 1118 — Nested BOS references inside token payload graphs

## Goal
Cover a BOS object record whose opaque `Value` contains a `[]any` payload referencing another BOS sequence that is also used by a later token. Parser construction must clone the complete reachable payload graph, preserve the shared sequence identity inside the snapshot, and detach it from caller-owned data.

## Scope
- Add one focused regression to existing `parser/parser_test.go`.
- The first BOS has a Resolver-backed root and an unreachable record whose nested `[]any` references the later BOS sequence.
- The Resolver mutates the caller-owned nested sequence during parsing.
- Assert the first token's nested snapshot pointer is identical to the later token's snapshot pointer, both are detached from caller storage, and the later AST retains the original value.
- No production changes unless the test exposes a defect.

## Checklist
- [x] Refresh main records, parser clone implementation, and adjacent nested/overlap/Resolver-mutation tests.
- [x] Identify missing graph edge: BOS sequence reference nested inside a `BinaryObject.Value` `[]any` payload, shared with a later top-level BOS token.
- [x] Archive plan before implementation.
- [x] Add focused test to `parser/parser_test.go`.
- [x] Verify nested snapshot identity, caller-storage detachment, and later BOS AST stability under Resolver mutation.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; no tests may be marked passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Previous increment test commit: `652c64c78a9afcb90627c5de59bdbcc69e1afa84`.
- Previous Go CI run `50533364826` (#3224) pending with no jobs; Runner Diagnostic `50533364842` (#2838) queued without steps/log URL.
- No actual test execution evidence was available for Increment 1117.

## Implementation
- Added `TestParserResolverMutationOfNestedBOSPayloadDoesNotChangeLaterTokenSnapshot` to existing `parser/parser_test.go`.
- The first BOS contains a Resolver-backed root and an unreachable record whose `[]any` value references the same nested BOS sequence used by the later token.
- Verifies the nested reference and later token point to the same cloned sequence, detached from caller storage; the Resolver mutates caller data to 99 while the later AST still contains original integer 42.
- Also verifies the resolved first root, one Resolver callback, and cached Program identity.
- Test commit: `d46aba4654919de4f28c40341441f656fc20d127`.
- No production changes and no new test file.
## CI observation
- Go CI run `50533605346` (#3225): pending with an empty Jobs list.
- Runner Diagnostic run `50533605418` (#2839): queued; validation job `155925406346` has no steps/log URL.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
