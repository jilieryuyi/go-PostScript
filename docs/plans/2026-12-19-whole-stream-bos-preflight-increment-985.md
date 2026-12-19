# Increment 985 — Whole-stream BOS preflight before resolver callbacks

- [x] Reused the existing BOS graph preflight (binaryObjectNodeWithResolverBudget with a nil Resolver) as the validation engine; no duplicate BOS validator was introduced.
- [x] Added a side-effect-free full parser traversal before the real traversal whenever a Resolver is configured; this checks every later BOS before any earlier ordinary EncodedName callback.
- [x] Reused the Parser's actual grammar traversal for preflight, preserving exact array/procedure/dictionary nesting and depth semantics without a separate delimiter-depth approximation.
- [x] The preflight uses the existing BOS traversal, preserving declared/reachable-record semantics, shared materialization budget, cycle/depth checks, and no Resolver calls.
- [x] Kept the existing per-BOS preflight in parseObject; the new dry run is isolated in a temporary Parser, leaving the real Parser cursor/depth untouched on preflight failure.
- [x] Extended the existing resolver-preflight test for a malformed later BOS after an ordinary EncodedName, and for earlier syntax-error precedence; no new test file.
- [x] Inspected CI #3022 logs and current CI #3033 / Runner Diagnostic #2647 queue states; follow-up validation remains pending.
- [x] Updated this plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG with implementation, test, formatting, and CI evidence.

## Baseline

- Branch: main; starting HEAD: e06632527a45c0a6f1d58b2171fb012f2185bc2b.
- parse() validates token kinds, spans, coordinates, and primitive payloads for the full stream before parsing.
- BOS graph preflight currently happens inside parseObject() for each BOS token, immediately before materializing that BOS with the Resolver. This protects records within one BOS token, but a preceding ordinary EncodedName token can already have invoked the Resolver before a later BOS token's malformed reachable record is discovered.
- Existing binaryObjectNodeWithResolverBudget(..., resolver=nil, ...) already performs graph shape, reference-range, depth, cycle, and expansion-budget checks without Resolver side effects.
- Existing Parser depth semantics use p.depth + 2 for BOS roots; the whole-stream pass must reproduce enclosing ASCII composite depth.
- Local Go execution is unavailable in this workflow; no test/format pass will be claimed without CI evidence.

## Implementation and test evidence

- Main implementation: 216e25d81f8fa76c544772d7880f2c02a6ae0f84 — parse() performs the normal token-stream source-order preflight, then, only when a Resolver is configured, runs parseTokens() on a temporary Parser with no Resolver. The real parser traverses only after the dry run succeeds.
- This approach deliberately replaced an initial delimiter-depth scan. A full no-Resolver parser traversal preserves grammar error precedence and exact nested depth behavior rather than approximating parser state from token delimiters.
- Resolver regression: d471ec4a2df03cdbec2c02617670b5122edb6d04 — an ordinary EncodedName followed by a BOS containing a malformed reachable integer must fail without Resolver calls.
- Error-precedence regression: d0845d7da9979dc6c7f0f70ceb231bb3f7e20253 — an earlier unexpected closing delimiter remains the reported error even when a malformed BOS follows.
- Formatting repair from CI evidence: 41a418e31a640423542dd4be93bfba020dc5f5e5 aligned a test struct field group in parser/parser_test.go.
- Performance guard: aef5e070a19b4c66c12aeb9a69b118bdebfba55c skips the dry run when no Resolver is configured.
- All Parser tests remain in parser/parser_test.go.

## CI evidence

- Go CI #3022 (Run 50503437083, checked out commit 68397ed) produced logs. The formatting step failed on one struct-field alignment in parser/parser_test.go; fixed on main in 41a418e. The lexer, parser, and VM package tests also reported failures on that older checkout; Parser statement coverage was 99.8%. Race detection failed. The three configured fuzz runs passed and go vet ./... completed successfully. This older run does not validate the new dry-run implementation.
- Go CI #3033 (Run 50503908467) is pending; Runner Diagnostic #2647 (Run 50503908410) is queued. No logs/results yet.
- Do not claim the current branch passes tests, race, formatting, or coverage until CI #3033 provides evidence.