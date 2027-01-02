# Increment 1209 — Parser recovery audit and queued-runner follow-up

- Branch: `main`
- Status: Static audit complete; executable validation pending
- Goal: continue the Parser correctness/coverage track while monitoring the current Go CI runner allocation; avoid speculative changes without executable evidence.

## Work plan
- [x] Refresh main HEAD and inspect the latest canonical Go CI run.
- [x] Inspect the queued job state and determine whether logs/artifacts are available.
- [x] Audit Parser complete-token preflight and token source-order validation.
- [x] Audit resolver callback isolation: malformed later input must be rejected before caller-controlled resolver side effects.
- [x] Audit BOS declared-root preflight/materialization and shared traversal budget at the Parser integration point.
- [x] Check Parse memoization for both successful and failed results.
- [x] Keep module tests consolidated; do not add a separate file for a narrow regression.
- [ ] Once a runner starts, inspect every step and retrieve diagnostics/coverage artifacts.
- [ ] Fix any current-SHA compile/test/coverage/race/fuzz/vet failures evidenced by the run.
- [ ] If coverage reports identify uncovered statements, add focused cases to existing Lexer/Parser test files and preserve the strict 100.0% gates.
- [ ] Run gofmt, focused package tests, and the complete suite in an executable environment.

## Findings
- Current main HEAD: `1ae9942549f8af5a5453fc5a63e0a5c8482450f7`.
- Go CI #3301 (`50551556109`) targets source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`; its single test job `155983250807` is Queued with no started steps/logs/artifacts.
- Parser performs complete token-stream source-order validation before parsing. With a resolver configured, it also performs a side-effect-free grammar/BOS preflight before materializing with the resolver.
- BOS parsing validates and materializes declared roots under shared traversal accounting; existing tests are colocated in `parser/parser_test.go`.
- Parse uses `sync.Once` to memoize both successful results and failures.
- The bounded static audit found no concrete defect that justifies an unvalidated source change.

## Test organization
Keep Lexer tests in `lexer/lexer_test.go`, Parser tests in `parser/parser_test.go`, and VM tests in `vm/vm_test.go`. No new test files are warranted for this audit.

## Validation and delivery status
- [x] Plan and incremental ledger archive prepared.
- [x] Main branch and CI job state refreshed.
- [x] Static Parser audit completed.
- [ ] CI execution, logs, coverage profiles, race/fuzz/vet outcomes pending.
- [ ] No test-pass or coverage claim is made until actual execution evidence is available.
