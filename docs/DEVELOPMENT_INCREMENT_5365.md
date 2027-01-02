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

## 2026-12-30 — Level 1 12-bit grayscale image cross-backend regression verified

- [x] Read the latest repository-root `debug.log` from commit `bf69f1d53a57a3941153239bdd5eb53f45997365`.
- [x] Confirm the local checkout pulled the PDF grayscale-stream assertion correction at `9f707c9f432d22f8ba9c0d737c35c4f857c8d841`.
- [x] Confirm `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s` passed (`render 2.998s`, exit code 0).
- [x] Verify the test covers the complete string source and procedure-source partial-final-row EOF case across PNG, JPEG, SVG, and PDF.
- **Status: LEVEL 1 12-BIT GRAYSCALE IMAGE CROSS-BACKEND REGRESSION VERIFIED.**

## 2026-12-30 — strengthen ordered grayscale pixel assertions

- [x] Tighten the Level 1 12-bit grayscale cross-backend regression to verify the exact row-position grayscale values and alpha state in PNG and embedded SVG output.
- [x] Tighten JPEG checks to compare each row against its corresponding expected grayscale sample (including white compositing for the transparent row), rather than accepting a matching unordered set.
- [ ] Re-run the focused cross-backend regression after strengthening the pixel-order assertions.
- **Next focused command:** `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s`.
- **Status: ORDERED PNG/JPEG/SVG PIXEL ASSERTIONS ADDED / VALIDATION PENDING.**

## 2026-12-30 — correct raster-row expectations in the 12-bit image regression

- [x] Inspect the failed ordered-pixel run: actual PNG/JPEG output reverses the PostScript source row order in raster coordinates; the procedure fixture's complete row is at raster y=1 and its transparent partial row at y=0.
- [x] Update PNG and embedded-SVG assertions to map raster row `y` to PostScript source row `1-y`, checking exact gray values and alpha per output coordinate.
- [x] Update JPEG checks to apply the same row mapping and compare transparent-row white compositing at its actual raster position.
- [ ] Re-run the focused cross-backend regression; the row-orientation correction is committed but not yet locally verified.
- **Next focused command:** `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s`.
- **Status: RASTER-ROW EXPECTATIONS CORRECTED / VALIDATION PENDING.**


## 2026-12-30 — correct SVG embedded-image row expectations

- [x] Read the latest repository-root `debug.log` from commit `f880776f4de21ad977f96faa2f6a8f46e32fc5eb`.
- [x] Confirm the focused cross-backend test still fails only in the SVG embedded-PNG row assertions; PNG and JPEG row checks pass.
- [x] Correct SVG expectations to use the PostScript source row order in the embedded PNG. The SVG image transform handles its displayed vertical orientation; the embedded raster itself is not row-reversed like the PNG/JPEG raster outputs.
- [ ] Re-run the focused cross-backend regression after correcting SVG expectations.
- **Next focused command:** `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s`.
- **Status: SVG EMBEDDED-RASTER ROW EXPECTATIONS CORRECTED / VALIDATION PENDING.**


## 2026-12-30 — cross-backend 12-bit grayscale regression verified

- [x] Read the latest repository-root `debug.log` from commit `531d3a3b4ba082860054c05b4aee5c2f0b1aa9ca`.
- [x] Confirm the local checkout pulled the SVG embedded-raster expectation correction at `bb83f7d91f7e9310a8298c1d8773ef4500019533`.
- [x] Confirm `go test ./render -run '^TestRenderEPSLevelOneTwelveBitImageAcrossBackends$' -count=1 -timeout=60s` passed (`render 2.642s`, exit code 0).
- [x] Verify the regression now checks ordered grayscale values and alpha for PNG, JPEG, and SVG, plus PDF grayscale samples and soft-mask alpha, for both complete string data and procedure EOF with a partial trailing row.
- **Status: LEVEL 1 12-BIT GRAYSCALE IMAGE CROSS-BACKEND REGRESSION VERIFIED.**
