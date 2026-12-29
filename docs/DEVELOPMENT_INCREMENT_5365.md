## Increment 5365 — Level 1 12-bit grayscale image across output backends

- [x] Read the latest repository-root `debug.log` and verify the local checkout was already up to date.
- [x] Reconfirm `TestImageDictionaryMultipleDataSourcesEOFBeforeFirstCompleteRow` passed (`vm` 0.545s, exit 0; latest root `debug.log`).
- [x] Reconfirm `TestImageOperatorSupportsTwelveBitSamples` passed (`vm` 2.656s, exit 0; latest root `debug.log`), including string, procedure, and truncated final-row cases.
- [ ] The latest root `debug.log` does **not** contain the requested `TestRenderEPSLevelOneTwelveBitImageAcrossBackends` command; its result remains unverified.
- [x] Add an EPS integration regression for the Level 1 operand-form 12-bit grayscale `image` operator.
- [x] Exercise both a complete string source and a procedure source that ends after a complete row plus a partial trailing row.
- [x] Check PNG pixel values and alpha, JPEG grayscale output over white, SVG embedded PNG content, and PDF RGB samples plus soft-mask alpha.
- [ ] Run the focused render regression on the local Go 1.26 checkout.
- **Next:** `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s`.
- **Status: CROSS-BACKEND REGRESSION ADDED / LOCAL VALIDATION PENDING.** No Go execution result is claimed for this increment.
