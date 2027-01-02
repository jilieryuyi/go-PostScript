# Increment 2186 — File token nested inline composite assertions

## Diagnosis
The previous test helper assumed every nested array has a `*object.Array` payload. However, `parseOneTokenSource` calls `normalizeRuntimeObject` only for the top-level parsed object. Nested arrays stored inside the outer runtime array can remain inline objects whose elements are in `Object.Children`. A nil payload on such an inline array is valid.

## Changes
- Update the existing `vm/vm_test.go` helper to read both pointer-backed arrays (`Len/Get`) and inline arrays (`Children`).
- Validate inline dictionary structure /a → nested /b → array [4].
- Preserve all four BOS encodings and normal/extended variants.
- No production code changes and no new test files.

## Validation
- [x] Root cause confirmed from `normalizeRuntimeObject`.
- [x] Regression assertions updated and committed to `main`.
- [ ] Run focused and full Go tests. Not executed through the GitHub file interface; CI is intentionally ignored.

Commit: `a144f2446ee2a4772ac414638ed7fb08d540fd74`.
