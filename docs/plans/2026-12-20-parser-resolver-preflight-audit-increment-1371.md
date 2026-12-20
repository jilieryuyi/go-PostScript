# Increment 1371 — Resolver preflight atomicity audit

Date: 2026-12-20
Branch: `main`
Base commit: `b54a3e73776055cb771d5de7969500bb27fd37b9`

## Scope

Review the parser's side-effect-free preflight contract when a caller-provided
system-name resolver is configured. Check later-token failures, nested ASCII
composites, nested and sibling BOS envelopes, malformed reachable records,
resource-budget failures, EOF framing, unknown token kinds, cached failures,
and parser cursor/depth rollback.

## Findings

- `Parser.parse` validates the complete token stream before parsing.
- When a resolver is configured, a separate resolver-free parser traverses the
  complete grammar and BOS materialization paths before the real parse can call
  the resolver.
- Existing tests cover malformed later BOS records, nested dictionary and
  Procedure/Dictionary/Array contexts, later BOS roots, reachable-reference
  failures, aggregate expansion-budget failures, malformed EOF framing,
  unknown token kinds, and cached failures.
- Assertions verify no resolver calls occur before successful preflight and
  that cursor/depth return to their entry state on failure.
- No missing preflight boundary or concrete production defect was identified.
  Avoid adding duplicate tests or changing production code without a new
  failing counterexample.

## Plan and status

| Item | Work | Status |
|---|---|---|
| 1371.1 | Trace resolver-free preflight in `Parser.parse` | [x] Complete |
| 1371.2 | Audit later BOS roots and reachable object-graph failures | [x] Complete |
| 1371.3 | Audit nested Array/Procedure/Dictionary failure rollback | [x] Complete |
| 1371.4 | Audit malformed payload, EOF, unknown-kind and expansion-budget precedence | [x] Complete |
| 1371.5 | Confirm cached failure and zero resolver side effects | [x] Complete |
| 1371.6 | Add only non-duplicative regression coverage if a concrete gap is found | [x] Complete — no verified gap |
| 1371.7 | Runtime validation | [x] Reused successful CI baseline #50593791693; this increment is documentation-only |

## Validation

CI #50593791693 for source commit `021241c` completed successfully:
normal tests, gofmt, 100.0% Lexer/Parser statement coverage, Race, all three
Fuzz jobs and Vet passed. This increment does not modify source files.

## Test organization

No test file was added. Parser tests remain grouped in
`parser/parser_test.go`.
