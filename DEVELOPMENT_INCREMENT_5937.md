# Increment 5937 — reject non-finite SVG path coordinates

## Change

The SVG corpus validator previously treated every non-empty path `d` attribute as drawing data. Non-finite path operands such as `NaN`, `Infinity`, or exponent values that overflow floating-point parsing should not qualify as valid drawable geometry.

- Added finite-number checks for numeric operands found in SVG path data.
- Reject explicit NaN/Infinity tokens and numeric operands that parse to non-finite float64 values.
- Preserve finite decimal and scientific-notation path coordinates.
- Added positive and negative regression cases.

## Validation

The first focused local run exposed incorrectly escaped regular-expression tokens: explicit NaN and Infinity were accepted. The expressions were corrected in commit `027f093a`; the focused test must be rerun before this increment can be marked verified.

Implementation committed to `main`; local Go execution is pending. Do not treat Increment 5937 as verified until this focused command passes:

```sh
go test ./render -run '^(TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage)$' -count=1 -timeout=600s
```

