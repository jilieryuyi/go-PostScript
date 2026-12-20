# Increment 1380 — BOS Type 6 immediately evaluated-name semantics audit

Date: 2026-12-20
Branch: `main`
Normative scope: Adobe *PostScript Language Reference*, Third Edition, §3.14.3 and Table 3.27 (Binary Object Sequence object type 6).

## Audit questions

1. Does Type 6 always materialize as `ImmediatelyEvaluatedName`, independent of the encoded executable/literal bit?
2. Is the system-name index resolved when a resolver is configured, while the token kind remains Type 6?
3. On resolver miss, is the original `EncodedSystemName` retained and still represented as Type 6?
4. Are empty successful names distinguished from misses?
5. Does malformed Type 6 metadata fail before resolver side effects?
6. Do source-level and pre-tokenized APIs agree on these semantics?

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1380.1 | Trace Type 6 decoding and Parser AST materialization | [x] Complete — lexer decodes Type 6 as `ImmediatelyEvaluatedName`; Parser retains that kind after successful resolution |
| 1380.2 | Audit executable/literal attribute independence | [x] Complete — Type 6 ignores record executable and encoded-name literal flags |
| 1380.3 | Audit resolver hit, miss, empty result, order and malformed-metadata preflight | [x] Complete — existing tests cover all listed cases |
| 1380.4 | Map findings to consolidated parser regression tests; add only a missing assertion if a real gap is found | [x] Complete — existing tests already cover the matrix; no redundant test added |
| 1380.5 | Archive findings and update cumulative plan/status/log/syntax support | [x] Complete — all cumulative documents updated |
| 1380.6 | Recheck CI #3540 and record exact SHA/result; do not claim unexecuted gates | [x] Complete — run remains queued with no runner steps |

## Evidence

- Implementation: `lexer/binary.go` Type 145/146 ordinary encoded names versus Type 6 object materialization in `parser/parser.go`.
- Existing tests: `TestParseResolvedBOSSystemNamesEndToEnd`, `TestParseResolvedBinaryObjectSequenceNames`, `TestParseBinaryEncodedSystemNameUsesLiteralAttribute`, `TestBinaryObjectNodeValidatesType6BeforeType3ResolverPreflight`, `TestParseSourceWithSystemNameResolverMixedOutcomes`, `TestParseBOSResolverMissPreservesEncodedNameSemantics`, and `TestBinaryObjectNodeExecutableAttributeMatrix`.
- Review found no concrete conformance defect or missing regression assertion. No source change is justified in this increment.

## Guardrails

- Stay on `main`; keep Parser tests in `parser/parser_test.go`.
- Do not equate a semantic audit with runtime test execution.
- CI #3540 for source SHA `858443f693d2fab01e35f54be2ce3ea68a234ff0` is still queued; continue tracking it.
