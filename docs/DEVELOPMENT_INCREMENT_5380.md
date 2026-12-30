# Development increment — include all-procedure planar EOF in the established VM test

Date: 2026-12-30

## Log review

The only root `debug*.log` is `debug.log`. It confirms the checkout fast-forwarded to `f3994bc5364681dc15868042d8e3166b1b65207f`. The executed mixed-source VM test passed (`vm 0.314s`, exit 0), but the separately named all-procedure test was not selected again.

## Test-selection correction

- Move the independently chunked all-procedure scenario into a helper invoked as a named subtest of `TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows`.
- Keep the all-procedure assertions intact: per-plane uneven chunk boundaries, complete-row retention, transparent partial row, image snapshot and raster pixels, and VM stack restoration.
- Remove the standalone test entry point so the existing repeatedly executed parent command necessarily runs both the six mixed-source masks and the all-procedure case.

## Validation

The current log does not validate this restructuring. Run the established parent test once; its output must include the nested `all-procedure-uneven-chunks-partial-row-eof` subtest.
