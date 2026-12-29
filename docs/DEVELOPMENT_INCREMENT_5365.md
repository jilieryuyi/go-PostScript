## Increment 5365 — Level 1 12-bit grayscale image across output backends

- [x] Read the latest repository-root `debug.log` and verify the local checkout was already up to date.
- [x] Confirm `TestImageDictionaryMultipleDataSourcesEOFBeforeFirstCompleteRow` passed (`vm` 0.841s, exit 0).
- [x] Confirm `TestImageOperatorSupportsTwelveBitSamples` passed (`vm` 0.266s, exit 0), including string, procedure, and truncated final-row cases.
- [x] Add an EPS integration regression for the Level 1 operand-form 12-bit grayscale `image` operator.
- [x] Exercise both a complete string source and a procedure source that ends after a complete row plus a partial trailing row.
- [x] Check PNG pixel values and alpha, JPEG grayscale output over white, SVG embedded PNG content, and PDF RGB samples plus soft-mask alpha.
- [ ] Run the focused render regression on the local Go 1.26 checkout.
- **Next:** `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s`.
- **Status: CROSS-BACKEND REGRESSION ADDED / LOCAL VALIDATION PENDING.** No Go execution result is claimed for this increment.
