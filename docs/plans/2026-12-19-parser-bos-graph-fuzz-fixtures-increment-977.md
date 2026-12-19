# Increment 977 — Parser BOS graph fuzz fixture and failure-boundary repair

- [x] Correct BOS graph fuzz fixtures whose reference offsets do not match the documented graph topology.
- [x] Align cycle-closure assertions with the materializer's path-local rule: a reference to an already-active object becomes an empty array leaf.
- [x] Align negative-reference assertions with the explicit negative offset/length diagnostic.
- [x] Correct nested composite source spans so BOS and delimiter token intervals are monotonic and non-overlapping.
- [x] Correct cached-Parse assertions: a cached failure preserves the cursor left by the first parse; it does not rewind it a second time.
- [ ] Keep all Parser tests in the existing `parser/parser_test.go`.
- [ ] Re-run Go CI and inspect Parser coverage; do not change production semantics solely to satisfy inconsistent fixtures.
- [ ] Update status and log with exact CI results and commit references.

## Evidence

Go CI #2986 log showed:
- Parser graph fuzz failures where expected cycle paths/depths did not match the actual object reference offsets.
- Multiple fuzz cases expected "outside sequence" for negative offsets, while implementation correctly reports "negative offset or length".
- Deep composite fuzz generated overlapping token source intervals and expected a cached second Parse call to reset the cursor, contrary to the `sync.Once` cached-error behavior.
- Parser statement coverage was 99.5%; uncovered statements included branches in `parseObject`, `parseComposite`, and `parseDictionary`.

## Verification

Test-fixture corrections committed in `85c340b`. Go CI #2990 and Runner Diagnostic #2604 are queued; no validation result for this revision yet.
