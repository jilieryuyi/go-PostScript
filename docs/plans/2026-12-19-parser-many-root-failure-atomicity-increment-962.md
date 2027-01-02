# Parser many-root failure atomicity fixtures — Increment 962

## Evidence

Runner Diagnostic #2525 for the EOF follow-up:
- EOF span/prevalidation fuzz cases selected in Increment 961 no longer appear in the Parser failure list.
- Parser coverage remains 97.5%; Lexer coverage remains 99.4%.
- Remaining deterministic failure `FuzzParserManyRootFailureAtomicity`:
  - seed #2 reports overlapping/out-of-order token spans before reaching the intended mismatched closing delimiter.
  - seed #3 intentionally omits EOF but expects parser traversal's unterminated-composite error; stream prevalidation rejects missing EOF first.
- Other remaining Parser failures include BOS resolver parity, cyclic/shared BOS graph semantics, deep composite BOS spans, and declared-root referenced-tail metadata. VM tests/Race remain separate.

## Scope

- Continue directly on `main`.
- Fix only `FuzzParserManyRootFailureAtomicity` in the existing `parser/parser_test.go`.
- Ensure all synthetic token spans are monotonic in append order.
- Align the no-EOF case with the Parser prevalidation contract (missing EOF at the last token End, cursor zero).
- Do not change production code or add test files.

## Checklist

- [x] Archive this plan before implementation.
- [x] Changed dictionary-root fixture construction to append the literal name and integer sequentially, avoiding duplicate source positions and reaching the mismatched-closer branch.
- [x] Changed the deliberately missing-EOF case to expect prevalidation's missing-EOF diagnostic at the final token End with cursor zero.
- [x] Recorded the first CI finding: `wantCursor` was introduced but the two cursor assertions still referenced `failureStart`; corrected both assertions in follow-up commit `3997c7c`.

## Validation note

Go CI #2912 / Runner Diagnostic #2526 exposed a compile error (`wantCursor` declared but unused), so that run does not validate the fixture behavior. Follow-up commit `3997c7c` wires both immediate and cached rollback assertions to `wantCursor`; fresh CI is pending.

## Acceptance

- Seed #2 reaches the mismatched-closer branch.
- Seed #3 expects missing-EOF prevalidation and cursor zero.
- Existing Parser tests remain grouped in `parser/parser_test.go`.
