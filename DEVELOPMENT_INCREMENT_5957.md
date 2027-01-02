# Increment 5957 — verify bracket-array stack boundaries and procedure literals

## Goal

Strengthen the VM regression coverage for source-level PostScript `[ ... ]` construction after the Dragon6 corpus fix.

## Changes

- Verify that constructing an array does not consume operands that were already on the operand stack.
- Verify that ordinary executable elements are evaluated during construction.
- Verify that a procedure literal inside the bracket array is retained as a procedure object and is not invoked merely because it is an array element.
- Keep the assertions in the existing `vm/dictionary_literal_test.go` module test file.

## Validation

The current root `debug.log` confirms all 55 sampled real EPS/PDF corpus cases now pass, including Dragon6, and the focused DeviceN backend regression passes. It does not include the VM bracket-array unit tests added in the preceding follow-up or this increment.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterEvaluatesArrayLiteralElements|TestInterpreterBuildsNestedAndEmptyArrayLiterals|TestInterpreterArrayLiteralPreservesStackPrefixAndProcedureValues)$' -count=1 -timeout=120s
```


## Follow-up — use a real operand-stack mark

The bracket-array continuation now places an actual PostScript mark on the operand stack when `[` begins and requires that exact boundary mark when `]` completes. This aligns array construction with the language's mark-based stack behavior: `pop`, `counttomark`, and `cleartomark` observe the boundary rather than an invisible depth counter. A regression covers `41 [ pop ]`: consuming the array mark must report `ErrUnmatchedMark` without consuming the caller's pre-existing operand.

The prior root `debug.log` still does not include the VM test run, so both the new mark-boundary regression and the existing array-literal tests remain pending local validation.
