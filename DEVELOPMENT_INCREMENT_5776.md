# Increment 5776: full filled-icon SVG geometry corpus and PNG failure diagnostics

## Findings from the supplied local test log

- The latest `debug.log` records 1,379 same-name EPS/PNG comparisons, not 250. The complete Git tree confirms 1,379 each of EPS, PNG, SVG, and PDF under `eps/icons/filled`.
- 1,378 PNG subtests are reported passing and `time-duration-60` is reported failing; the package exits 1 after 33.21 seconds. The supplied log omits the failing subtest's diagnostic message, so its failure stage is not yet established.
- No rendering threshold was changed and the failing sample was not excluded.

## Changes

- Added `TestRenderEPSRepositoryCorpusFilledIconSVGGeometryReferences` to discover and validate every same-stem EPS/SVG pair in the filled-icon corpus. It reuses the existing source-bounds, reference/rendered viewBox, and non-empty vector-path checks; missing references are reported as unavailable rather than counted as passes.
- Added a failure-stage cleanup diagnostic to the PNG comparison helper, including the exact source and reference paths. This is intended to make the next focused rerun actionable if the tester again omits the original fatal message.

## Validation

**Pending local execution.** Run:

```bash
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=180s
```

The PNG suite must retain the 0.70 foreground-IoU threshold. Review the `time-duration-60` diagnostic before changing rendering behavior or fixture expectations.
