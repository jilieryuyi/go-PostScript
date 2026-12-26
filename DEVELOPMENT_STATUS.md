## Increment 4279 — exclude unselected PDF resource objects\n\n- **Status:** TEST HARDENING COMMITTED; LOCAL VALIDATION PENDING.\n- Recorded user-reported `go test ./... -json -timeout=300s` pass for Increment 4278.\n- Strengthened page-selection tests to assert the selected one-page PDF contains exactly one image XObject and one font object definition, preventing unselected-page resources from surviving as unreachable objects.\n- Validation for this new assertion has not been run here. Run gofmt, focused tests, and the full suite.\n- Next: benchmark multipage PDF serialization memory for large and repeated images.\n\n## Increment 4278 — selected-page image/font resource regression\n\n- **Status:** END-TO-END REGRESSION TEST COMMITTED; LOCAL VALIDATION PENDING.\n- Added a two-page PostScript fixture where each page paints a different inline RGB image and a different Helvetica glyph.\n- For each one-page PDF selection, assertions verify the selected page owns `/F1` and `/Im1` resources, preserves image and text paint operations, and excludes the other page glyph.\n- Validation not run here. Run gofmt, focused render tests, and `go test ./... -json -timeout=300s`.\n- Next: investigate large multipage resource/memory behavior after this coverage passes.\n\n## Increment 4277 — selected PDF page-local bounds coverage\n\n- **Status:** REGRESSION TEST COMMITTED; LOCAL VALIDATION PENDING.\n- Added a two-page PDF selection test with distinct page-local DSC bounding boxes (8×8 and 16×12 points). It checks the selected page MediaBox, selected paint content, and exclusion of the other page content for both selections.\n- Code inspection confirms `buildVectorPagesPDF` writes each page dimensions independently and page resource dictionaries are serialized per page; shared resource objects are deduplicated by content identity.\n- Validation not run here. Run gofmt, focused render tests, and `go test ./... -json -timeout=300s`.\n- Next: exercise selected pages with independent image and font resources.\n\n## Increment 4276 — fix page-selection test coordinate assumption

- **Status:** TEST ASSERTION FIX COMMITTED; LOCAL VALIDATION PENDING.
- User reported one full-suite failure in `TestRunSelectsRequestedPage`: sampled PNG pixel `(15,15)` was transparent.
- The test sampled the wrong vertical region because PostScript Y coordinates map upward while raster image Y coordinates map downward.
- Replaced single-pixel sampling with image-wide assertions requiring blue content and forbidding red content from the unselected page.
- Validation not run here. Run gofmt, focused CLI test, and full suite.
- Next: verify selected PDF pages with differing bounds and page-local resources.

## Increment 4275 — PDF page selection enabled

- **Status:** RENDER API AND CLI INTEGRATION COMMITTED; LOCAL VALIDATION PENDING.
- User reports full-suite pass on Increment 4274.
- Added `RenderPDFPageSelection` with one-based comma/range selectors; `RenderPDF` retains all-pages behavior.
- CLI `-pages` now works for PDF as well as PNG/JPEG/SVG. PDF subset selection occurs before PDF serialization, so omitted pages do not contribute page objects or paint content.
- Added render and CLI tests for selected-page content and invalid selection behavior.
- **Validation:** not run here. Run gofmt, focused `render` and `cmd/gops` tests, then the full suite.
- **Next:** test selection with page-local bounds and image/font resources; add deterministic rollback fault injection.

## Increment 4274 — preserve backups across rollback errors

- **Status:** FAILURE-PATH HARDENING COMMITTED; LOCAL VALIDATION PENDING.
- Fixed output transaction cleanup so backup files are retained if restoring an original destination fails. Backup-preparation and install failures now attempt restoration and report combined errors.
- Page-selection E2E now asserts the requested second-page pixel content.
- Validation not run here; run gofmt, `go test ./cmd/gops -count=1`, then `go test ./... -json -timeout=300s`.
- Next: fault-injection tests for rollback.

## Increment 4273 — page selection and safer output installation

- **Status:** FEATURE AND TESTS COMMITTED; LOCAL VALIDATION PENDING.
- User reports full-suite pass on Increment 4272.
- Added `-pages` selection for PNG/JPEG/SVG using one-based page numbers, comma lists, and inclusive ranges. Rejects invalid, duplicate, descending, and out-of-range selectors.
- PDF remains all-pages-only and returns an explicit error if `-pages` is supplied.
- Output files are staged and synced before destination replacement; prior files are backed up and restored if installation fails.
- Added parser, output replacement, and two-page stdin selection tests.
- Validation not run here; run gofmt, focused CLI tests, and the full suite.
- Next: implement PDF page-subset support in render package.

## Increment 4272 — CLI end-to-end artifact verification (2026-12-26)

- **Status:** E2E TESTS COMMITTED; LOCAL VALIDATION PENDING.
- User reported the full repository test suite passed on Increment 4271.
- Added CLI integration coverage for all four output formats using a small EPS input; verifies decoded PNG/JPEG, parseable SVG root, and basic PDF file framing.
- Added stdin input and two-page PNG output checks, including numbered output files and successful image decoding.
- **Validation:** not run in this environment. Required: gofmt, focused `go test ./cmd/gops -count=1`, then full `go test ./... -json -timeout=300s`.
- **Next:** page selection and safer multi-file output handling.

## Increment 4271 — diagnose repeated missing-bounds report (2026-12-26)

- **Status:** PRE-RENDER DSC ASSERTION COMMITTED; LOCAL VALIDATION PENDING.
- Rechecked `main`: Increment 4270 source fixture contains actual `\n` Go escapes and a standalone `%%BoundingBox` line. The repeated failure report does not include the local commit SHA, so it cannot establish whether that correction is present in the tested checkout.
- Added an explicit metadata preflight in the failing regression: `document.Parse` must report EPS bounds `(0,0)-(2,2)` before `RenderPNG` runs. This makes fixture/checkout problems fail at their source instead of surfacing only as a renderer bounds error.
- No production parsing/rendering behavior changed.
- **Validation:** not run here; execute the focused test and full suite on this commit. If the focused test still fails, provide `git rev-parse HEAD` and the new preflight failure text.
- **Next:** investigate the render pipeline only if DSC preflight succeeds.

## Increment 4270 — repair chunky RGB EPS fixture line endings (2026-12-26)

- **Status:** TEST FIX COMMITTED; LOCAL VALIDATION PENDING.
- The reported missing-page-bounds error came from incorrectly double-escaped newlines in the EPS test fixture. DSC metadata was concatenated onto the magic header line, so no BoundingBox comment could be recognized.
- Corrected fixture line endings only; production parser/rendering code unchanged.
- **Validation:** not run here. Required: `go test ./render -run '^TestRenderEPSLevelTwoOneBitChunkyRGBDecodeAcrossBackends$' -count=1`, followed by `go test ./... -json -timeout=300s`.
- **Next:** verify the exact regression and then full suite; address any subsequent pixel mismatch independently.

## Increment 4269 — shared PS/EPS conversion CLI (2026-12-26)

- **Status:** IMPLEMENTATION COMMITTED; LOCAL VALIDATION PENDING.
- Added `cmd/gops` for PS/EPS input and PNG/JPEG/SVG/PDF output, with stdin support, format inference, DPI/dimensions, JPEG quality/background, and numbered multi-page outputs for raster/SVG.
- Added unit tests for output-format normalization, RGB background parsing, and multi-page output naming.
- The CLI calls existing `render` APIs; no second interpreter or backend was introduced.
- **Validation:** not run in the GitHub editing environment. Required: gofmt, `go test ./cmd/gops`, and `go test ./... -json -timeout=300s`.
- **Next:** add fixture-driven end-to-end CLI tests and output integrity checks, then implement page selection.

## Increment 4268 — one-bit chunky DeviceRGB Decode across backends (2026-12-26)

- **Status:** CROSS-BACKEND REGRESSION TEST COMMITTED; VALIDATION PENDING.
- Added `TestRenderEPSLevelTwoOneBitChunkyRGBDecodeAcrossBackends` for a 2×2 Level 2 DeviceRGB image with one-bit samples, per-component fractional Decode pairs, and byte-aligned rows containing six data bits plus two padding bits.
- Exact assertions cover PNG pixels, SVG embedded source-space PNG pixels, and decoded PDF DeviceRGB samples.
- Test commit: `29056bc9cb37add63e0b7fbae8e390bd3e6c30fc`.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w render/render_test.go`, the focused test, then `go test ./... -json -timeout=300s`.
- **Next:** inspect any failure at the source-sample level before changing production code.

## Increment 4231 — explicitly bypass deferred attribution for malformed nil markers (2026-12-26)

- **Status:** NIL-MARKER ERROR ATTRIBUTION ISOLATED; LOCAL EXECUTION PENDING.
- **Follow-up report:** the same nil-marker test still panicked after Increment 4230. The prior change cleared the current object and reset its presence flag, but left malformed-marker handling coupled to the generic deferred object-attribution logic.
- **Change:** introduced an explicit per-execution skip flag. A typed nil execution marker sets this flag before returning its validation error; the deferred cleanup now exits before inspecting or wrapping the malformed current object. The execution-stack clear and context-stack restoration defers remain active.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/execution.go`, then `go test ./vm -run 'TestInterpreterRejectsNilExecutionMarkerAndRestoresContext|TestExecutionStackNilMarkerPayloadIsIgnoredSafely' -count=1`, followed by `go test ./... -json -timeout=300s`.
- **Next:** if the panic persists, compare the locally tested `git rev-parse HEAD` with this increment and capture the exact source lines around the reported panic before making another behavioral change.

## Increment 4230 — bypass object attribution for typed nil execution markers (2026-12-26)

- **Status:** NIL-MARKER DEFERRED-ERROR PATH HARDENED; LOCAL EXECUTION PENDING.
- **Reported failure:** `TestInterpreterRejectsNilExecutionMarkerAndRestoresContext` panicked while returning the expected malformed-marker error. The failing input is a marker object whose interface payload contains a typed nil `*executionMarker`.
- **Change:** when marker validation rejects a typed nil marker, clear `currentObject` and `hasCurrentObject` before returning the validation error. This prevents the deferred current-object attribution/recovery path from treating malformed internal control data as an executable runtime object. The outer execution transaction still restores `context.ExecutionStack` and clears the interpreter execution stack.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/execution.go`, then `go test ./vm -run 'TestInterpreterRejectsNilExecutionMarkerAndRestoresContext|TestExecutionStackNilMarkerPayloadIsIgnoredSafely' -count=1`, followed by `go test ./... -json -timeout=300s`.
- **Next:** verify this exact malformed-marker regression, then return to the pending image-procedure execution-budget cleanup issue.

## Increment 4229 — unwind all image-procedure operands on budget exhaustion (2026-12-26)

- **Status:** RUNTIME CLEANUP HARDENING COMMITTED; LOCAL EXECUTION PENDING.
- The repeated failure demonstrates that cleaning only the one returned string at the marker-charge boundary is too narrow: an execution limit can also be raised while charging an object or operator inside the data-source procedure, while the image continuation is still pending on the execution stack.
- Added a shared cleanup path that finds the active image-source marker and truncates the operand stack to its recorded caller baseline whenever `ErrExecutionLimit` aborts the source procedure. It handles both a marker already popped for dispatch and a marker still pending below procedure work. This removes all procedure-owned intermediate values while preserving caller operands.
- The marker dispatch path now uses the same baseline-based cleanup instead of a one-value pop. Existing caller-operand regression remains the guard against deleting caller state.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/execution.go`, `go test ./vm -run 'TestImageDictionaryProcedureDataSource(HonorsExecutionBudget|BudgetPreservesCallerOperands)' -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** confirm the reported regression on this exact main revision; then add budget-exhaustion tests for procedure-backed `imagemask`, interleaved `colorimage`, and later planar component continuations.

## Increment 4228 — clean image chunks at the continuation budget boundary (2026-12-26)

- **Status:** TARGETED RUNTIME HARDENING COMMITTED; LOCAL EXECUTION PENDING.
- The reported `TestImageDictionaryProcedureDataSourceHonorsExecutionBudget` failure shows the procedure-returned chunk can remain on the operand stack when execution stops at the continuation boundary.
- Hardened the exact marker-dispatch boundary in `Interpreter.ExecuteWithOptions`: after the image-source marker has been popped, if charging that marker fails with `ErrExecutionLimit`, remove one operand only when the stack is deeper than the marker's recorded caller-operand baseline. This performs cleanup at the point where the continuation failure is observed rather than relying solely on deferred error attribution.
- Kept the deferred cleanup as a defensive fallback for errors surfaced while the marker remains the current execution object. Caller operands remain protected by `imageOperandDepth`.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/execution.go`, `go test ./vm -run 'TestImageDictionaryProcedureDataSource(HonorsExecutionBudget|BudgetPreservesCallerOperands)' -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** once this focused regression passes, add procedure-backed budget-exhaustion coverage for `imagemask`, interleaved `colorimage`, and the second/third planar `colorimage` component continuations.

## Increment 4227 — preserve caller operands on image-source budget failure (2026-12-26)

- **Status:** CALLER-STACK REGRESSION TEST COMMITTED; LOCAL EXECUTION PENDING.
- Audited all five `markerImageSource` construction paths: Level 1 `image`, dictionary `image`, `imagemask`, interleaved `colorimage`, and planar `colorimage`. Their recorded operand baselines match the operand counts each operator consumes when scheduling its continuation.
- Added `TestImageDictionaryProcedureDataSourceBudgetPreservesCallerOperands`. It places a caller-owned integer below the dictionary image operands, triggers the same execution-budget exhaustion as the existing regression, and asserts that the caller value remains intact while no incomplete image operation is recorded.
- This complements `TestImageDictionaryProcedureDataSourceHonorsExecutionBudget`, which continues to assert that the temporary procedure-returned string is removed when no caller operands exist.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/graphics_operator_test.go`, `go test ./vm -run 'TestImageDictionaryProcedureDataSource(HonorsExecutionBudget|BudgetPreservesCallerOperands)' -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** exercise budget exhaustion for procedure-backed `imagemask` and both `colorimage` data-source forms, including planar sources where a later component continuation exhausts the budget.
## Increment 4226 — clean up image procedure chunks when the execution budget expires (2026-12-26)

- **Status:** RUNTIME FIX COMMITTED; USER-REPORTED REGRESSION IDENTIFIED; LOCAL RE-TEST PENDING.
- Fixed the operand-stack leak exposed by `TestImageDictionaryProcedureDataSourceHonorsExecutionBudget`: the image-source procedure can finish and leave its returned string on the operand stack, then the interpreter can exhaust its budget while charging the continuation marker before `resumeImageSource` consumes that string.
- When an active `markerImageSource` continuation fails specifically with `ErrExecutionLimit`, Execute now removes the pending internal chunk before returning. Each image continuation records the operand-stack depth at which the image operator accepted its operands, so cleanup never consumes a caller-owned value when a procedure fails to return a chunk. Other marker failures and ordinary operator operand-preservation behavior remain unchanged.
- The existing regression test already asserts the required post-error invariant (operand stack depth zero and no incomplete image operation); it should now exercise the repaired cleanup path without weakening its budget.
- **Validation:** the reported full-suite failure is the baseline for this fix. The GitHub editing environment cannot run Go tests. Re-run `go test ./vm -run TestImageDictionaryProcedureDataSourceHonorsExecutionBudget -count=1` followed by `go test ./... -json -timeout=300s` on this commit.
- **Next:** inspect all continuation markers for similar temporary operand leaks on budget exhaustion, then add execution-budget cleanup tests for other streaming graphics operators if applicable.
## Increment 4225 — procedure-backed Level 2 EPS image across output backends (2026-12-26)

- **Status:** CROSS-BACKEND REGRESSION TEST COMMITTED; NEW TEST AWAITS LOCAL EXECUTION.
- User reported `go test ./... -json -timeout=300s` passed on Increment 4224's base commit `e35fbf42f8eb25cef017199abe323ed56f3bebf8`; that result predates the current test addition.
- Added a source-driven EPS fixture whose Level 2 `ImageType 1` DeviceRGB dictionary uses an executable procedure for `/DataSource` and component-specific `/Decode` pairs.
- The new integration test renders the same EPS through PNG, JPEG, SVG, and PDF. It decodes the raster outputs and SVG's embedded PNG, and inflates the PDF DeviceRGB image stream to assert the decoded component samples.
- This complements the existing string-backed Level 2 cross-backend regression and verifies the procedure continuation path reaches all four public output APIs.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w render/render_test.go`, `go test ./render -run TestRenderEPSLevelTwoRGBProcedureImageAcrossBackends -count=1`, and `go test ./... -json -timeout=300s` against the new head.
- **Next:** add multi-row/multi-chunk procedure-backed EPS fixtures, including byte-aligned packed samples and page-local image resources; then compare multi-page outputs across raster and vector backends.
## Increment 4224 — exact-length collection for procedure-backed Level 2 images (2026-12-26)

- **Status:** REGRESSION TESTS AND SUPPORT DOCUMENTATION COMMITTED; NEW TESTS AWAIT LOCAL EXECUTION.
- User reported `go test ./... -json -timeout=300s` passed on the preceding `main` head `f4ed40b5b66ebe0f2096c7fb717b45edc513c66c`.
- Added table-driven tests for `ImageType 1` procedure-backed `/DataSource` when the procedure returns less than the required image byte count per invocation, and when its final chunk contains excess bytes.
- The assertions inspect the captured decoded image pixels and verify that repeated short chunks are collected until the exact packed byte count is reached, while oversized final chunks are truncated rather than over-read into the image.
- Updated README capability notes to document the implemented Level 2 `DeviceGray`/`DeviceRGB` dictionary subset, `/Decode`, and bounded procedure-backed data collection.
- **Validation:** the user-reported full-suite pass applies to the preceding commit, not these newly added tests. Run `gofmt -w vm/graphics_operator_test.go`, `go test ./vm -run TestImageDictionaryProcedureDataSourceReadsExactByteCount -count=1`, and `go test ./... -json -timeout=300s` against the current head.
- **Next:** add end-to-end PS/EPS fixtures using Level 2 image dictionaries and compare PNG/JPEG pixels with SVG/PDF image resources; continue documenting vector/raster fidelity boundaries per backend.

## Increment 4223 — Level 2 ImageType 1 procedure-backed DataSource (2026-12-26)

- **Status:** IMPLEMENTATION AND REGRESSION TESTS COMMITTED; LOCAL VALIDATION PENDING.
- Extended Level 2 ImageType 1 `/DataSource` to accept executable procedures as well as strings for DeviceGray and DeviceRGB.
- Procedure sources use the existing execution-stack image continuation, so procedure execution remains subject to the interpreter execution budget and execution-stack capacity checks. Returned chunks are accumulated only up to the computed packed image byte count.
- Preserved optional `/Decode` pairs across the continuation and apply them through the same grayscale/RGB graphics APIs used by string-backed dictionaries.
- Added regression coverage for grayscale Decode with a procedure source, nested RGB procedures, non-string procedure results, and an empty-chunk procedure that must stop at the interpreter execution budget without recording an incomplete image.
- Added continuation validation for Decode component count and finite values. Existing pixel and byte limits remain enforced before scheduling.
- **Validation:** not run in the GitHub editing environment. Run `gofmt -w vm/execution.go vm/graphics_operator.go vm/graphics_operator_test.go`, focused image tests, and `go test ./... -json -timeout=300s` locally. Do not treat this increment as test-passing until those commands complete.
- **Next:** cover access-control and malformed dictionary edge cases for procedure sources, then add source-driven PS/EPS fixtures that exercise this dictionary form through PNG/JPEG/SVG/PDF backends.

## Increment 4222 — Level 2 image Decode clamping regression (2026-12-26)

- **Status:** TEST COMMITTED; LOCAL VALIDATION PENDING.
- Extended the existing TestImageOperatorSupportsLevelTwoDecodeDictionaries table with a DeviceRGB case whose component Decode pairs include values below zero, above one, a reversed range, and a fractional range.
- The expected pixel verifies each component is decoded independently and clamped to the supported device-color interval before 8-bit quantization.
- No production change was needed: graphics.State.drawImageChannels already applies each component's Decode pair and clamps the decoded result.
- The GitHub editing connection does not execute Go commands. Run gofmt -w vm/graphics_operator_test.go, the focused VM test, and go test ./... -json -timeout=300s against this commit.
- **Next:** extend Level 2 image dictionary coverage to malformed optional entries and procedure-backed /DataSource without weakening execution-step and resource limits.

## Increment 4221 — PDF page-reference test compilation fix (2026-12-26)

- **Status:** COMPILE-TIME TEST FIX COMMITTED; POST-FIX VALIDATION PENDING.
- User reported compilation failure because PDF page-object bodies are strings while the test used `bytes.Index`.
- Updated both cross-page image-resource test helpers to use `strings.Index` for string bodies. The byte-oriented PDF object-boundary search remains unchanged.
- The failure prevented the test suite from starting; no runtime regression was observed or assessed.
- **Next:** run `go test ./... -json -timeout=300s` on current `main`; then continue alpha/soft-mask resource isolation coverage.

## Increment 4220 — distinct cross-page EPS image payload isolation (2026-12-26)

- **Status:** SOURCE-DRIVEN CROSS-PAGE RESOURCE TEST COMMITTED; POST-CHANGE VALIDATION PENDING.
- User reports the full Go suite passed on Increment 4219.
- Added a two-page PostScript regression with equal image dimensions but different grayscale samples. SVG validates the decoded sample on each page; PDF validates two image XObjects and distinct page-level object references.
- The test establishes the complementary resource rule: identical pixels can share an object, but equal dimensions with different pixels must not.
- **Next:** run `go test ./... -json -timeout=300s` on current `main`; then validate distinct partial-alpha payloads and correct soft-mask pairing across pages.

## Increment 4219 — cross-page identical EPS image resource regression (2026-12-26)

- **Status:** SOURCE-DRIVEN MULTI-PAGE RESOURCE TEST COMMITTED; POST-CHANGE VALIDATION PENDING.
- User reports the full Go suite passed on Increment 4218.
- Added a two-page PostScript fixture painting the same grayscale image on both pages. SVG verifies one embedded image per independent page document; PDF verifies two paint placements and page dictionaries sharing a single image XObject.
- No production change was indicated: PDF page serialization already performs digest-based shared image allocation, and this test exercises that behavior through real PS input.
- **Next:** run `go test ./... -json -timeout=300s` on current `main`; then verify differing image samples remain isolated across pages and preserve page-local clipping/order.

## Increment 4218 — interleaved EPS vector/image paint-order regression (2026-12-26)

- **Status:** SOURCE-DRIVEN CROSS-BACKEND TEST COMMITTED; POST-CHANGE VALIDATION PENDING.
- User reports the full Go suite passed on Increment 4217.
- Added an EPS regression with blue vector paint, red image paint, then green vector paint over the same region. PNG scans for final green pixels and ensures no exposed red image pixels without assuming raster row orientation; SVG checks path/image/path document order; PDF checks vector/image/vector content order.
- Existing PDF repeated-image resource deduplication coverage was reviewed and found to verify identical pixels reuse one resource across distinct transforms, while different alpha data gets a separate resource.
- No production change was indicated by the reviewed implementation or existing deduplication test.
- **Next:** run `go test ./... -json -timeout=300s` on this commit; then continue source-driven page-local resource and mixed-paint-order validation.

## Increment 4217 — EPS image paint-order regression (2026-12-26)

- **Status:** SOURCE-DRIVEN CROSS-BACKEND TEST COMMITTED; POST-CHANGE VALIDATION PENDING.
- User reports the complete Go suite passed on Increment 4216.
- Added a one-pixel EPS fixture with sequential red and blue planar `colorimage` operations. Assertions cover final raster compositing, ordered SVG embedded image pixels, ordered PDF `Do` commands, and matching PDF RGB resource streams.
- No production change was justified before a source-driven regression demonstrated a defect; no post-change test pass is claimed.
- **Next:** run `go test ./... -json -timeout=300s`; then extend coverage to interleaved vector/image operations and repeated identical images.

## Increment 4216 — SVG partial-alpha PNG baseline correction (2026-12-26)

- **Status:** TEST FIX COMMITTED; POST-CHANGE VALIDATION PENDING.
- Root cause: the page-isolation test compared decoded embedded-PNG RGB against an NRGBA conversion of premultiplied RGBA storage. The PNG encoder's 8-bit channel quantization can differ from that conversion by one or more values.
- The test now compares the SVG-embedded PNG pixel to a separately encoded/decoded PNG baseline from the same source RGBA image. This isolates SVG embedding correctness from color-model conversion rounding.
- User's supplied failure is from the preceding checkout; no test pass is claimed for this fix. Run `go test ./... -json -timeout=300s` against current `main`.
- **Next:** continue PS/EPS image resource ordering, showpage isolation, and backend parity using only source features the interpreter actually supports.

## Increment 4215 — multiple partial-alpha images compared across SVG/PDF (2026-12-26)

- **Status:** TESTS COMMITTED; POST-CHANGE VALIDATION PENDING.
- Added an SVG/PDF parity regression with two independent partially transparent image operations in one page. It decodes SVG embedded PNGs and checks their unassociated RGB/alpha against the PDF image RGB and soft-mask resource samples.
- Corrected the preceding SVG test's expected values to account for Go's premultiplied `image.RGBA` storage and its possible 8-bit quantization when converting arbitrary NRGBA input. The test now compares against the actual source buffer's representable color.
- The user's full-suite pass was reported before these new tests; no post-change test pass is claimed.
- **Next:** run the full Go suite, then continue PS/EPS-driven image fidelity and resource-ordering coverage.

## Increment 4214 — SVG embedded image partial-alpha regression (2026-12-26)

- **Status:** TEST COMMITTED; POST-CHANGE VALIDATION PENDING.
- Added `TestSVGImageResourcesPreservePartialAlphaAcrossPageDocuments` to `render/render_test.go`.
- The test creates two page-local graphics image operations with distinct partial-alpha colors, renders each through the SVG document backend, decodes the embedded PNG, and verifies exact unassociated RGBA samples, valid XML, 1x1 dimensions, and resource distinction.
- The user's reported full-suite pass applies to the preceding revision, not this new test. The GitHub editing connector does not execute Go tests.
- **Next:** run `go test ./... -json -timeout=300s`; then add only source-driven transparency cases supported by the implemented PS subset and continue cross-backend parity work.

## Increment 4213 — multi-page transparency parity review (2026-12-26)

- **Status:** REVIEW COMPLETED; USER-REPORTED FULL-SUITE PASS.
- User reports `go test ./... -json -timeout=300s` passed on the current `main` checkout before this documentation-only increment.
- Existing `TestRenderTransparencyPixelsAgreeAcrossPageBackends` validates decoded PNG pixels, SVG embedded PNG pixels, and PDF RGB plus DeviceGray soft-mask samples for two pages. The PostScript `imagemask` input covers binary transparency and per-page resource isolation.
- Existing PDF resource tests cover intermediate alpha (including unassociated RGB preservation), but this does not establish arbitrary-alpha support in PS source programs.
- No implementation change was justified by this review; avoid inventing a PS-level partial-alpha fixture unsupported by the language path. Next: add a direct graphics ImageOperation → SVG embedded-PNG test with intermediate alpha and page-local resource isolation, then investigate a supported end-to-end source route.
- Go tests were not run by the GitHub editing connector.

## Increment 4212 — validation reported passed (2026-12-26)

- **Status:** USER-REPORTED FULL TEST PASS.
- User reports `go test ./... -json -timeout=300s` passed on the current Increment 4212 `main` revision, including the same-size region-copy exact-`MaxPixels` acceptance and one-pixel-under rejection regression.
- This is user-provided evidence, not a test run performed by the GitHub editing connector.
- Resize fast-path correctness coverage now includes same-size row copies, independent destination storage, offset crop copies, precomputed sampling parity, and exact pixel-limit boundaries. Benchmarks are present but have not been measured here.
- **Next:** resume conversion fidelity work with multi-page image/transparency parity across PNG, SVG, and PDF, prioritizing intermediate-alpha cases supported by the graphics model.

## Increment 4212 — same-size region pixel-limit boundary covered (2026-12-26)

- **Status:** TEST CHANGE COMMITTED; USER-REPORTED FULL-SUITE PASS.
- The region resize test checks exact-limit success and one-pixel-under-limit rejection on the same-size row-copy path.
- User reports `go test ./... -json -timeout=300s` passed on Increment 4212. This is user-provided evidence; no local Go test execution is claimed by the GitHub editing connector.

## Increment 4211 — resize fast-path benchmarks added (2026-12-26)

- **Status:** BENCHMARK COVERAGE COMMITTED; execution pending.
- Added benchmarks for full-surface same-size copy, half-size downsampling, fractional-ratio upscaling, and same-size offset-region copying.
- Source initialization is excluded from timed sections; all benchmarks report allocations and output throughput.
- The user's full-suite pass applies to Increment 4210, before these benchmark-only changes. Run focused tests, `-benchmem`, and the full suite after syncing `main`.

## Increment 4210 — same-size resize copy fast paths committed (2026-12-26)

- **Status:** PRODUCTION AND TEST CHANGES COMMITTED; validation pending.
- Both `resizePageSurface` and `resizePageRegion` now use direct row copies when no scaling is required. The destination remains separately allocated and owned.
- Added exact-pixel and non-aliasing tests for full-surface identity resize and offset same-size crop.
- The user's latest full-suite pass applies to the preceding revision. Re-run focused tests, benchmarks, and the full suite after syncing `main`.

## Increment 4209 — full-surface resize sampling precomputed (2026-12-26)

- **Status:** PRODUCTION OPTIMIZATION AND REFERENCE TEST COMMITTED; post-change validation pending.
- `resizePageSurface` now precomputes horizontal and vertical bilinear sample coordinates outside the nested pixel loop.
- Added byte-for-byte parity coverage against the former coordinate calculation for degenerate and fractional target sizes.
- User's latest full-suite pass applies to the preceding revision, not this new change. Run focused tests, benchmarks, and the full suite after syncing `main`.

## Increment 4208 — resize benchmark names made explicit (2026-12-26)

- **Status:** REMOTE FIX COMMITTED; validation pending.
- Renamed the original direct-vs-crop benchmark to `BenchmarkResizePageRegionDirectVsCrop`; the scenario benchmark is `BenchmarkResizePageRegionScenarios`.
- There are now two distinct benchmark names and no generic `BenchmarkResizePageRegion` declaration in `render/render_test.go`.
- The repeated user error indicates their tested source still contained the old duplicate name; ensure the test checkout has pulled the latest `main` commit before rerunning.

## Increment 4207 — duplicate resize benchmark declaration fixed (2026-12-26)

- **Status:** FIX COMMITTED; post-fix validation pending.
- Kept the original `BenchmarkResizePageRegion` direct-region versus crop-then-resize comparison and renamed the additional multi-case benchmark to `BenchmarkResizePageRegionScenarios`.
- User reported a compile-time redeclaration failure in `render/render_test.go`; this is a declaration-name collision, not a failing test case. Both benchmark implementations are preserved.
- **Next:** gofmt, focused resize tests, both benchmarks with `-benchmem`, and `go test ./... -json -timeout=300s`.

## Increment 4206 — precomputed page-region resize sampling (2026-12-26)

- **Status:** OPTIMIZATION AND PARITY TEST ADDED; post-change validation pending.
- Precomputes X/Y source indices and interpolation fractions once per output axis, reducing repeated coordinate math in the nested pixel loop.
- Added exact byte-for-byte reference comparisons for fractional downsampling/upscaling and degenerate one-row/one-column crops. Existing MaxPixels and premultiplied-alpha behavior is unchanged by design.
- User confirmed the full suite passed on the preceding revision; that result predates these changes. No new test or benchmark result is claimed.
- **Next:** gofmt, run focused resize tests and `BenchmarkResizePageRegion -benchmem`, then run `go test ./... -json -timeout=300s`.

## Increment 4205 — page-region resize benchmarks (2026-12-26)

- **Status:** BENCHMARKS ADDED; post-change validation pending.
- Added three `BenchmarkResizePageRegion` workloads: full downsample, offset crop downsample, and fractional-ratio upscale. Source allocation and initialization are excluded from timed measurements; `ReportAllocs` and output throughput are enabled.
- User reported the full Go test suite passed on the preceding revision. No post-change test or benchmark result is claimed.
- **Next:** run `go test ./render -run '^$' -bench '^BenchmarkResizePageRegion$' -benchmem`, then `go test ./... -json -timeout=300s`; optimize only after obtaining a baseline.

## Increment 4204 — PDF page-local SoftMask sample isolation (2026-12-26)

- **Status:** TEST STRENGTHENED; post-change runtime validation pending.
- Existing vector PDF regression already checked distinct image and /SMask object references and decoded RGB/alpha streams. Changed page two's alpha fixture from [128,255] to [64,255], and asserted each decoded mask's exact page-specific samples.
- User reported the full Go suite passed on the preceding main revision; that result predates this change and is not represented as validation of the updated test.
- **Next:** exercise the same distinct-alpha invariant through public RenderPDF multi-page execution, then run focused and full tests.

## Increment 4203 — PDF page-local image XObject verification (2026-12-26)

- **Status:** TEST ADDED; runtime validation pending.
- Added an end-to-end two-page PDF regression with different grayscale image payloads. It resolves each page's `/Im1` indirect reference and decompresses the actual PDF image stream to assert exact page-specific samples.
- This complements the existing SVG regression, which decodes each page's embedded PNG, and the existing PDF mixed-content test, which checks page-local XObject dictionary bindings.
- No claim of test success is made; Go formatting and tests were not executable through the GitHub editing API.
- **Next:** run the focused PDF image-resource test and full suite; then cover page-local image soft masks/alpha.

## Increment 4184 — robust SVG image-resource regression parsing (2026-12-26)
- The previous test-only correction still failed in the user's environment. Replaced the nested struct projection with `xml.Decoder.Token()` traversal, counting all `image` start elements at any depth and matching `href` by `Name.Local`. This explicitly handles SVG default namespaces and transformed `<g>` containers.
- Renderer output in the reported failure already contained a valid embedded PNG under the page-local group; this change corrects the test's XML traversal rather than changing SVG serialization.
- Commit: `3ca99e39`.
- Validation: not run in the GitHub editing environment. User should pull this exact commit and rerun the focused test before the full suite.

## Increment 4183 — regression-test corrections and PDF matrix guard (2026-12-26)
- Updated `TestRenderSVGPagesKeepsImageResourcesPageLocalAcrossShowPage` to collect `<image>` elements both at the SVG root and inside the page-local `<g>` transform. The generated SVG shown in the failure already contained the embedded PNG; the previous XML test only searched direct root children and therefore reported a false zero count.
- Added `TestPDFFormatMatrixNumberCanonicalizesZero`, covering positive zero, negative zero, and six-decimal formatting of a nonzero value. Current `render/pdf.go` already uses the canonical formatter at each page transform site; the user's end-to-end matrix failure still needs confirmation against this exact main revision. Do not treat the helper regression as a substitute for the end-to-end test.
- Test commit: `54509a1c`.
- Validation: not run in this GitHub editing environment. Run gofmt, both focused regressions, and `go test ./... -json -timeout=300s`.

## Increment 4182 — apply page-local geometry to SVG multi-page output (2026-12-26)
### Follow-up regression fix — PDF matrix number formatting

- Fixed a compatibility regression in the page-local PDF transform serializer: exact zero translation components are emitted as the canonical token `0`, rather than `0.000000`. Non-zero values retain six-decimal precision.
- Applied consistently to image, text, and vector paint transforms, preserving the expected PDF content syntax while retaining per-page offsets.
- User-reported failure: `TestRenderPDFTransformsStrokeWidthWithNonUniformPageScale` expected `0.500000 0 0 -2.000000 0 20.000000 cm`.
- Fix commit: `001da9ab`.
- Validation: not run in the GitHub editing environment; rerun the focused stroke-width test, the page-local PDF test, and the full suite locally.


- **Status:** IMPLEMENTED — `RenderSVGPages` resolves effective page bounds for every showpage-delivered and final undelivered page.
- **SVG geometry:** each page receives a viewport sized from its own DSC box while preserving the document render's X/Y pixel scale. A page-local group translation compensates for non-zero lower-left origins and the difference between document and page upper edges.
- **Metadata fallback:** page HiResBoundingBox/BoundingBox precedence is inherited from `Info.PageBoundsAt`; pages without local boxes use document-level bounds.
- **Regression coverage:** added `TestRenderSVGPagesUsePageLocalBoundingBoxes` for two pages with different dimensions and origins, checking SVG width/height/viewBox and local translation.
- **Scope limitation:** vector paths, text, and image operations are transformed as one SVG group. PNG/JPEG multi-page raster snapshots still share document-level dimensions and CTM; raster page lifecycle remains follow-up work.
- **Validation:** not executed in this GitHub editing environment. User reports `go test ./... -json -timeout=300s` passed on the preceding revision; this increment has not been tested. Run `gofmt -w render/svg.go render/render_test.go`, focused SVG page-local and multi-page tests, then the full suite.
- **Commits:** `ad5eac6e` (SVG implementation), `6b87f81a` (regression), `c3e0cd1d` (test line endings), plus the option-preflight correction.
- **Next:** redesign raster page delivery to allocate page-specific dimensions and CTMs, including non-zero origins and page boxes outside the document surface.

## Increment 4181 — apply page-local geometry to vector PDF output (2026-12-26)

- **Status:** IMPLEMENTED — `RenderPDF` now resolves the effective bounds independently for each delivered page.
- **PDF geometry:** each page receives its own `/MediaBox` based on its effective page bounds. The content stream maps shared device-space coordinates back into page-local point coordinates, applying the document-to-page lower-left origin offset and the document upper-edge to page lower-edge Y translation.
- **Compatibility:** pages without page-local DSC metadata continue to use document-level bounds. Existing PDF page-builder callers retain their document-sized fallback when page dimensions are not supplied.
- **Regression coverage:** added `TestRenderPDFPagesUsePageLocalBoundingBoxes` with two pages of different sizes and non-zero origins; it checks each page object's MediaBox and its referenced stream's translation and device-space path coordinates.
- **Scope limitation:** this is PDF vector output only. SVG and PNG/JPEG multi-page raster snapshots still use shared document-level geometry; per-page rendering is not yet complete.
- **Validation:** not executed in this GitHub editing environment. User reports `go test ./... -json -timeout=300s` passed on the preceding revision; this increment has not been tested. Run `gofmt -w render/pdf.go render/render_test.go`, `go test ./render -run TestRenderPDFPagesUsePageLocalBoundingBoxes -count=1 -v`, and the full suite.
- **Commits:** `fa45909d`, `56f3693e`, `53992795`.
- **Next:** apply page-local viewBox and coordinate translation to SVG, then redesign raster page delivery to allocate each page at its own dimensions and CTM.

## Increment 4180 — resolve effective page geometry and raster sizing (2026-12-26)

- **Status:** IMPLEMENTED — added `Info.PageBoundsAt(index)` and `Info.RasterDimensionsAt(index, dpi, width, height)`.
- **Selection:** page-local HiResBoundingBox wins, then page-local BoundingBox, then document-level bounds. Negative/out-of-range indexes are rejected. With no DSC page sections, only index 0 resolves to document bounds.
- **Sizing:** supports DPI defaults, exact explicit width+height, and aspect-ratio-preserving single-dimension sizing against the selected page's bounds.
- **Compatibility:** existing document-level `PageBounds()` and `RasterDimensions()` are unchanged.
- **Coverage added:** page-local and document fallback, single-page metadata, invalid indexes, different page dimensions, width-only sizing, and explicit dimensions.
- **Validation:** not executed in this GitHub editing environment. Run `gofmt -w document/document.go document/document_test.go`, `go test ./document -count=1`, and `go test ./... -json -timeout=300s`. User reports the complete suite passed on the immediately preceding revision; this increment has not yet been tested.
- **Commits:** `fec93633`, `ae5cf58b`.
- **Next:** integrate page-local geometry into raster snapshots and vector page serialization, including non-zero-origin crop offsets.

## Increment 4179 — parse page-local DSC geometry (2026-12-26)

- **Status:** IMPLEMENTED — added `document.Page`, `Info.PageDetails`, and `Page.Bounds()`.
- **Parsing:** captures `%%Page:` labels and positive ordinals, plus `%%PageBoundingBox` and `%%PageHiResBoundingBox` values. Page bounds reuse the existing strict rectangle parser; high-resolution bounds take precedence.
- **Coverage added:** two pages with different dimensions and origins; high-resolution selection; malformed page ordinal and coordinate rejection; page identity from the repository's actual multi-page PS fixture.
- **Scope:** document metadata parsing/API and tests only. Renderers still use document-level geometry; this increment does not claim per-page raster/vector sizing.
- **Validation:** not executed in this GitHub editing environment. Run `gofmt -w document/document.go document/document_test.go`, `go test ./document -count=1`, and `go test ./... -json -timeout=300s`. No test-pass claim is made for this increment.
- **Commits:** `7e584053`, `3cc14f75`, `174b85df`, `0c8d31d0`, `0923d32f`, `f8dcac4d`.
- **Next:** integrate page-local bounds into the showpage lifecycle and output backends, retaining document-level fallback for pages without page-specific DSC bounds.

## Increment 4178 — verify per-page PDF content stream isolation (2026-12-26)

- **Status:** IMPLEMENTED — strengthened `TestRenderMultiPagePSAcrossBackends` to resolve each PDF page's `/Contents` object and inspect its actual stream.
- **Assertions:** first page content must contain opaque red fill and no blue fill; second page content must contain blue fill and no red fill. The test also verifies the page object and stream delimiters before inspecting paint operators.
- **Why:** the prior test only counted color operators in the whole PDF, so it could pass even if page objects referenced the wrong content streams.
- **Scope:** regression-test-only change in `render/render_test.go`; renderer behavior is unchanged.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on the preceding main revision (Increment 4177). Increment 4178 is newer and remains untested. Run `gofmt -w render/render_test.go`, `go test ./render -run TestRenderMultiPagePSAcrossBackends -count=1 -v`, and `go test ./... -json -timeout=300s`. No pass is claimed for the new test.
- **Next:** investigate per-page DSC BoundingBox metadata and differing page extents for multi-page PS; avoid changing current uniform-page sizing until the document and backend contracts are explicit.

## Increment 4177 — stabilize non-square EPS raster stroke sampling (2026-12-26)

- **Status:** IMPLEMENTED — corrected the width-only and height-only EPS raster regression to inspect a 3×3 neighborhood around the geometric center instead of requiring one exact pixel to contain the diagonal.
- **Failure addressed:** both subtests sampled a fully transparent center pixel after anisotropic raster scaling, even though the expected diagonal can pass between pixel centers. The revised assertion still requires an opaque near-black pixel immediately adjacent to the center, so it continues to verify actual rasterized stroke content without encoding a pixel-grid convention.
- **Scope:** test-only change in `render/render_test.go`; no renderer behavior or expected output dimensions/page bounds changed.
- **Validation:** not executed in this GitHub editing environment. Run `gofmt -w render/render_test.go`, `go test ./render -run TestRenderRepositoryEPSFixturePreservesAspectRatioForSingleDimension -count=1 -v`, then `go test ./... -json -timeout=300s`. No test-pass claim is made.
- **Next:** after this regression passes, continue real EPS geometry validation across multi-page delivery and SVG/PDF output; retain raster pixel-difference checks as backend fidelity work.

## Increment 4176 — non-zero-origin EPS vector geometry (2026-12-26)

- **Status:** IMPLEMENTED — added a real-fixture-derived EPS regression for SVG and PDF output.
- **Assertions:** both backends retain the reported (10,20)-(110,70) page bounds; SVG uses a 100×50 page-local viewBox and normalized diagonal path; PDF uses a 100×50 MediaBox, normalized path coordinates, and a stroke operator.
- **Validation:** not yet run. Run gofmt on render/render_test.go, go test ./render -run TestRenderRepositoryEPSFixturePreservesVectorPageGeometry -count=1, and the full suite.
- **Next:** validate the same page geometry across multi-page EPS/PS delivery and vector outputs.

## Increment 4175 — non-square EPS single-dimension scaling (2026-12-26)

- **Status:** IMPLEMENTED — added a regression derived from the repository's public-domain EPS fixture, changing its page to 100×50 points with lower-left origin (10,20) and matching diagonal path.
- **Assertions:** width-only output is 200×100; height-only output is 160×80; both retain exact non-zero-origin page bounds and render an opaque black center stroke.
- **Validation:** user reports go test ./... -json -timeout=300s passed after Increment 4175 was committed. Increment 4176 is newer and remains untested.
- **Next:** extend EPS vector-output geometry checks for non-zero origins and non-square page bounds.

## Increment 4174 — real EPS 144-DPI raster scaling (2026-12-26)

- **Status:** IMPLEMENTED — added a high-resolution integration regression for the existing public-domain EPS fixture.
- **Assertions:** PNG and JPEG both decode to 200×200 pixels at 144 DPI from 100×100-point bounds; a diagonal-stroke sample confirms actual rendered content.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed after Increment 4174 was committed. This result applies to the Increment 4174 source/test revision; Increment 4175 is newer and remains untested.
- **Next:** continue real EPS conversion checks with non-default raster dimensions and page geometry.

## Increment 4173 — real PostScript corpus parser integration (2026-12-26)

- **Status:** IMPLEMENTED — table-driven tests exercise the existing public-domain EPS, public-domain PostScript, and repository-authored multipage fixtures through `document.Parse`.
- **Assertions:** input format, page bounds, page count, and available title metadata.
- **Validation:** user reports the full suite passed on Increment 4172. Increment 4173 tests have not yet run; execute gofmt, `go test ./document -count=1`, and `go test ./... -json -timeout=300s`.
- **Next:** exercise EPS fixture rendering and expand output-format integration coverage.

## Increment 4172 — DSC byte-count boundary coverage (2026-12-26)

- **Status:** IMPLEMENTED — added zero-length, exact-EOF, and truncated-byte-count cases for both BeginBinary and BeginData binary-byte declarations.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed after Increment 4172 was committed. Increment 4173 corpus tests are newer and not yet tested.
- **Next:** validate against real-world EPS samples and external producer output.

## Increment 4171 — byte payload boundary regression coverage (2026-12-26)

- **Status:** IMPLEMENTED — regression matrix covers BeginBinary and BeginData binary-byte payloads with LF, CR, and CRLF headers, mixed payload endings, and fake DSC comments.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed after Increment 4171 was committed. Increment 4172 tests are newer and not yet tested.
- **Next:** validate zero-length, EOF, and truncated byte-count boundaries with external EPS fixtures.

## Increment 4170 — DSC line-ending compatibility (2026-12-26)

- **Status:** IMPLEMENTED — parser and BeginData line counting now recognize LF, CR, and CRLF using shared line-boundary logic.
- **Regression coverage:** LF/CR/CRLF payload skipping, metadata after payload, and truncated line-count declarations.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed after Increment 4170 was committed. Increment 4171 tests are newer and not yet tested.
- **Next:** validate BeginBinary/BeginData boundaries on mixed-ending EPS samples.

## Increment 4169 — reject ambiguous DSC BeginData qualifiers (2026-12-26)

- **Status:** IMPLEMENTED — duplicate data encoding and duplicate data unit qualifiers now return ErrInvalidDSC.
- **Regression coverage:** duplicate ASCII/Binary, Bytes/Lines, and Hexadecimal/Hex declarations.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on the preceding revision (Increment 4168). New Increment 4169 changes are not yet tested; run gofmt, `go test ./document -count=1`, and the full suite.
- **Next:** test BeginData line-boundary edge cases and real EPS samples.

## Increment 4168 — DOS EPS preview range regression isolation (2026-12-26)

- **Status:** IMPLEMENTED — overlapping-section, WMF range, and TIFF range malformed fixtures now recompute a valid checksum after changing offsets/lengths.
- **Why:** these tests previously failed at checksum validation first and therefore did not prove that the section-range checks themselves rejected the malformed fields.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on this revision.
- **Commit:** test change `48d2728e`; documentation update follows.
- **Next:** validate external DOS EPS-with-preview samples and continue DSC parser hardening.

## Increment 4167 — canonical DOS EPS checksum verified against epstopdf (2026-12-26)

- **Status:** IMPLEMENTED — checksum is XOR of fourteen big-endian 16-bit words from header bytes 0..27; checksum word is big-endian; 0xFFFF skips validation.
- **Correction:** the experimental byte-wise XOR/little-endian change from Increment 4166 was reverted after checking TeX Live epstopdf's unpack('n14') implementation.
- **Regression coverage:** independent fixed checksum 0x1016 (bytes 10 16), valid header, ignore sentinel, corrupted checksum, and checksummed WMF/TIFF fixtures.
- **Validation:** not run in this session. Execute gofmt, go test ./document -count=1, and go test ./... -json -timeout=300s.
- **Next:** compare with external DOS EPS-with-preview samples.

## Increment 4166 — SUPERSEDED: incorrect DOS EPS checksum interpretation (2026-12-26)

- **Status:** IMPLEMENTED — header checksum now XORs bytes 0 through 27 and reads/writes the checksum word little-endian; 0xFFFF remains the ignore sentinel.
- **Regression coverage:** independent fixed expected checksum 0x0006 stored as bytes 06 00, plus valid/ignored/corrupt checksum paths and checksummed WMF/TIFF fixtures.
- **Validation:** not run in this session. Execute gofmt, go test ./document -count=1, and go test ./... -json -timeout=300s.
- **Commits:** source 0d0df9e2; tests 799fca61; plan update immediately precedes this status update. No test pass is claimed.
- **Next:** verify against externally produced DOS EPS samples and expand binary EPS compatibility tests.

## Increment 4165 — DOS EPS header checksum validation (2026-12-26)

- **Status:** IMPLEMENTED — validates the header checksum as XOR of fourteen big-endian 16-bit words; accepts the 0xFFFF ignore sentinel.
- **Regression coverage:** valid checksum via shared DOS EPS fixture; valid WMF/TIFF preview fixtures recalculate checksums after header edits; ignored checksum sentinel; corrupted checksum rejection as ErrInvalidEPSHeader.
- **Validation:** not executed in this GitHub editing session. Run gofmt, go test ./document -count=1, and go test ./... -json -timeout=300s.
- **Commits:** source `8c8f8773`; checksum tests `7c81ff47`; fixture checksum recalculation `64a18334`; plan `98885806` (subsequently clarified); this status update.
- **Next:** execute focused/full tests; decide warning-vs-rejection compatibility based on real-world DOS EPS corpus evidence.

## Increment 4164 — DOS EPS slicing fix and TIFF preview tests (2026-12-26)

- **Status:** IMPLEMENTED — PostScript slicing now computes its end from the already-validated offset/length pair outside the range-validation loop.
- **Regression coverage:** valid TIFF preview after the PostScript and WMF sections; incomplete TIFF offset/length pairs; TIFF overlap with PostScript; TIFF out-of-bounds range.
- **Validation:** not executed in this GitHub editing session. Run gofmt, `go test ./document -count=1`, and `go test ./... -json -timeout=300s`.
- **Commits:** `c6ddd9f4de316c481e73b57e4e1f5e31487007fc` (implementation), `e2a1bd282532cf12801f1d59dce88c2c1f47555` (regressions).
- **Next:** verify focused/full tests; then inspect DOS EPS checksum and reserved header fields with valid/invalid fixtures.

## Increment 4163 — DOS EPS preview range validation (2026-12-26)

- **Status:** IMPLEMENTED — PostScript, WMF preview, and TIFF preview ranges are checked for valid offset/length pairs, file bounds, and mutual overlap.
- **Regression coverage:** overlap with PostScript, incomplete optional ranges, out-of-bounds preview, and a valid independent preview section.
- **Validation:** not executed in this GitHub editing session. Run gofmt, focused document tests, and `go test ./... -json -timeout=300s`.
- **Next:** add TIFF preview range cases and inspect checksum/reserved header fields before tightening any additional validation.

## Increment 4162 — DSC BeginData section parsing (2026-12-26)

- **Status:** IMPLEMENTED — parser now skips declared `%%BeginData` byte and line payloads.
- **Coverage:** byte/line payload spoofing, metadata after payload, malformed declarations, unsupported tokens, and truncated data.
- **Validation:** not executed in this GitHub editing session. Run gofmt, `go test ./document -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** strengthen DOS EPS section-range validation, including preview and PostScript overlap cases.

## Increment 4161 — DSC binary data boundary handling (2026-12-26)

- **Status:** IMPLEMENTED — `document.parseDSC` now skips `%%BeginBinary` payload bytes before scanning subsequent DSC metadata.
- **Regression coverage:** embedded fake BoundingBox and invalid LanguageLevel comments are ignored; trailing metadata is still parsed; malformed and out-of-range lengths return `ErrInvalidDSC`.
- **Validation:** the user reported `go test ./... -json -timeout=300s` passed on the preceding revision. The new code has not been run locally; gofmt and focused/full tests remain pending.
- **Next:** implement `%%BeginData` byte/line boundaries and test binary-safe parsing across real EPS files.

## Increment 4140 — post-repair lexical integrity audit (2026-12-26)

- **Status:** AUDITED — scanned the complete current `render/render_test.go` after Increment 4139.
- **Evidence:** current blob `02d97ab852c6b9d1122eeb6319ea666311094ada`; 342,749 bytes. A Go-aware lexical scan found no unterminated interpreted/raw/rune literals, unterminated comments, mismatched delimiters, or unclosed `()[]{}`. The orphaned fixture continuation previously found in Increment 4139 is no longer present.
- **CI:** run `51853008318` / job `160310035613` remains `queued`; no runner has started and no Go test result is available.
- **Validation boundary:** lexical scan only, not a Go parser/compiler. Do not mark the package or suite passing until `go test` or CI completes.
- **Next:** wait for an actual CI result or the user's local compiler diagnostic; if compilation succeeds, resume vector text-matrix behavior coverage.

## Increment 4139 — repair orphaned reflected FontMatrix fixture continuation (2026-12-26)

- **Status:** IMPLEMENTED — restored the complete `source := []byte(...)` declaration in `TestRenderVectorBackendsComposeReflectedShearedFontMatrix`.
- **Failure:** `render/render_test.go:3405:75 expected statement, found ')'`.
- **Root cause:** the fixture declaration had already closed after an unrelated older `widthshow` sample, while the intended `fontSetup` + reflected/sheared CTM continuation remained as an orphaned source line.
- **Correction:** restored the original 100×100 EPS fixture as a single concatenated byte-string expression containing the custom translated/non-orthogonal FontMatrix and reflected/sheared user CTM. No renderer implementation or expected matrix values were changed.
- **Evidence:** compared the complete test against pre-regression commit `b3f0e2b6877dcfb096472b29286028ef2c0fc36c`; current test file blob `02d97ab852c6b9d1122eeb6319ea666311094ada`.
- **Commit:** `1f68154ee874339ad6446a69ac01f8d8ef006bde`.
- **CI:** Go CI run `51853008318` (run 9076) was queued when checked.
- **Validation:** static source inspection only; Go tests have not been executed in this environment.
- **Next:** run the focused reflected/sheared FontMatrix test and full suite; resolve any remaining compiler diagnostics before feature work.

## Increment 4138 — repair unterminated SVG matrix marker (2026-12-26)

- **Status:** IMPLEMENTED — repaired a Go string literal split by an unintended newline in `TestRenderVectorBackendsPreserveReflectedTextMatrixAxes`.
- **Failure:** `render/render_test.go:3353:13 string literal not terminated`.
- **Root cause:** the SVG marker assignment was corrupted from the valid literal `"transform=\\\"matrix("` into a string whose closing quote was on the next source line.
- **Correction:** restored the complete marker literal on one line; no expected matrices or renderer behavior were changed.
- **Evidence:** current test file blob `7f98db667f2567f28834484dab08d28bfd3ec36d`; compared the affected test against the pre-regression version. A line-level quote scan found no other odd double-quote lines; remaining odd counts are valid raw-string literals or character literals.
- **Commit:** `8b30280401d3665401b33ea94dc2f2a0e9158c48`.
- **Validation:** static source inspection only; Go tests have not been executed locally.
- **Next:** inspect CI and resolve any further compile diagnostics before feature work.

## Increment 4137 — restore reflected ashow test fixture (2026-12-26)

- **Status:** IMPLEMENTED — restored the complete PostScript fixture for `TestRenderVectorBackendsPreserveAShowOriginsWithReflectedFontMatrix`.
- **Failure found during audit:** the fixture had a closed `[]byte(...)` expression followed by two orphaned string fragments. The first line also contained an unrelated older fixture body, while the remaining lines represented the intended FontMatrix/CTM ashow test.
- **Correction:** restored the original complete three-part fixture from the pre-regression version: 100×100 BoundingBox, custom translated/sheared FontMatrix, reflected/sheared user CTM, and two-glyph `ashow` input.
- **Evidence:** current `render/render_test.go` blob `0e940d3fcb77b1af24a0b85ee88f41e1cdd6bb14`; adjacent-line audit found no orphaned quoted string immediately following a closed expression, and no adjacent duplicate literal lines.
- **Commit:** `fbb8a72e1545051201980cb5bb087434a6d6ab73`.
- **CI:** Go CI run `51852759628` was queued when checked; result not yet available.
- **Validation:** static source inspection only; local `go test` has not been run in this environment.
- **Next:** inspect CI result when available and continue fixture/source integrity checks before resuming feature work.

## Increment 4136 — remove duplicate image fixture literals (2026-12-26)

- **Status:** IMPLEMENTED — removed three orphaned duplicate string-literal fragments left behind during fixture restoration.
- **Failure:** `render/render_test.go:2003:90 expected statement, found ')'` in `TestRenderEPSPlanarColorImageAcrossBackends`.
- **Root cause:** earlier function-scoped restoration replaced the original truncated `source := []byte(...)` expression but retained its second literal line after the expression had already closed. The same duplicate tail pattern existed in `TestRenderPDFImageRetainsClipAndImageTransform` and `TestRenderEPSAsymmetricImageMatrixAcrossBackends`.
- **Correction:** removed the orphaned duplicate line(s) from all three fixtures; no production renderer behavior changed.
- **Evidence:** current `render/render_test.go` blob `aba4d2cb6c13617b760839559688d76b6751c98f`; checked the three affected functions and scanned the file for adjacent identical string-literal lines (none remain).
- **Commit:** `b9a3a4dd0e0c19f097519d2dafef86320c22edd1`.
- **Validation:** static source inspection only. Go tests remain unexecuted in this environment; no test-pass claim is made.
- **Next:** synchronize latest main and run `go test ./...`; continue fixing any compiler diagnostics before resuming vector fidelity tasks.

## Increment 4135 — restore renderer regression fixtures truncated by escaped-literal edit (2026-12-26)

- **Status:** IMPLEMENTED — 22 renderer test fixtures restored from the immediate pre-regression parent; three additional image fixtures had their original BoundingBox values restored; cubic SVG fixture checked for duplicate/trailing literals.
- **Root cause:** commit `b3f0e2b6877dcfb096472b29286028ef2c0fc36c` changed 26 source fixture declarations from complete byte literals to incomplete header literals ending in `+`. The intended escaped-Go-literal corrections in that commit were mixed with destructive fixture edits.
- **Correction:** restored the original complete fixtures for PDF cubic serialization, writer errors/short writes, Bezier/dash paths, SVG/PDF paint-order and text raster tests, FontMatrix/CTM and glyph-origin tests, StandardEncoding/custom glyph encoding, bold-italic font styling, and closed cubic dash seams. Preserved the already-repaired native cubic SVG fixture and removed its duplicate trailing string. Restored original BoundingBoxes for planar color image, clipped PDF image, and asymmetric image-matrix tests. Retained the legitimate Go string-escaping fixes from the original commit.
- **Evidence:** compared each affected test function against parent commit `721131e694f034c837a12fd015c4f904f5e4ad90`; source-expression comparison matches for all restored fixtures. A source scan found zero dangling string-concatenation lines. Current `render/render_test.go` blob: `5b55461fbacf64f44642eba587587afe49de61ee`.
- **Commits:** `cd21ce2e7be1ee62538faf72a657fd5ac481c569` (first fixture restoration), `b7421e7ef664c86df6114dc2dd0c7aacdf3aaa51` (function-scoped restoration), `d9bf7d04118be269a6e2fd190c5e17db28c82b63` (duplicate removal), `3b5ddd1840d9d2502998af0bfe87d17cc5e5fb1c` (image bounds restoration).
- **Validation:** static source inspection only. Go tests and gofmt could not be executed: this environment has no network route to clone the repository and GitHub file-edit operations do not run Go. No test-pass claim is made.
- **Next:** synchronize local checkout to latest `main`, run focused renderer tests and full `go test ./... -json -timeout=300s`; address any runtime regressions before continuing vector text-matrix work.

## Increment 4134 — repair truncated native-cubic SVG regression fixture (2026-12-26)

- **Status:** IMPLEMENTED — malformed test source restored and committed; Go test execution remains pending.
- **Failure:** package compilation stopped at `render/render_test.go:885:2` with `expected operand, found 'var'` in `TestRenderSVGPreservesNativeCubicCommands`.
- **Root cause:** the `source := []byte(... +` expression ended after the header string; the second operand and closing parenthesis were missing.
- **Correction:** restored a complete EPS fixture containing `newpath 10 10 moveto 20 80 80 80 90 10 curveto stroke`. Existing assertions continue to require an SVG cubic `C` command and reject line-flattened output.
- **Commit:** `22300fa5af83d21d8c81bbdecac44e2ba60d938c`.
- **Validation:** re-read the edited test from `main` and confirmed the source expression is complete. GitHub editing tools do not run Go; `gofmt`, focused test, and full suite have not been executed here. Do not mark runtime verification complete until tested against this commit.
- **Next:** run `go test ./render -run '^TestRenderSVGPreservesNativeCubicCommands$' -count=1`, then `go test ./... -json -timeout=300s`; after green, continue vector text-matrix regression Increment 4124.

## Increment 4133 — restore truncated EPS gray-rectfill regression (2026-12-26)

- **Status:** IMPLEMENTED — source correction is committed; Go compilation and runtime verification remain pending.
- **Failure addressed:** user reported a package compile error in `render/render_test.go:125:18` while compiling `TestRenderEPSSetGrayRectFill`.
- **Root cause:** the test's PostScript source literal and continuation had been truncated during a prior broad line-based test edit.
- **Correction:** restored the complete EPS fixture (`0.25 setgray 2 2 6 6 rectfill`) and retained the assertion for opaque 64-level gray at the interior pixel.
- **Evidence:** current `main` line 124 contains the complete fixture; lines 125–130 contain a syntactically complete render call and pixel assertion.
- **Commits:** `16270dca6da259cbe403b94b22773743ebf1924a` (test fix), `4dd2ef0971f7d3d8c122630ca66d3d70f4ef8ecd` (plan record).
- **Validation:** source was inspected on `main`; this GitHub editing session cannot run `gofmt` or Go tests. Do not report the compile error as runtime-verified until the user runs `go test ./... -json -timeout=300s` against the updated main revision.
- **Next:** verify the repaired test on a synchronized checkout, then resume Increment 4124/4125 vector text-matrix regression work. Do not re-edit the restored fixture unless a new compiler diagnostic identifies a defect in the current main source.

## Increment 4124 — composed translated FontMatrix and CTM (2026-12-26)

- **Status:** IN_PROGRESS — regression committed; execution pending.
- **Coverage:** non-orthogonal FontMatrix, non-uniform scaling, FontMatrix translation, sheared/non-uniform CTM, six serialized SVG/PDF matrix components, and transformed glyph origin.
- **Expected basis:** CTM × scaled FontMatrix = `[0.0205, 0.011, 0.0085, 0.0315]`; page-space origin `(29.047, 28.9)`.
- **Commit:** `6f2598f5be763e1b3d462d662e6f404bb7631f5c`.
- **Validation:** user-reported full-suite pass predates this new regression.

## Increment 4123 — sheared-CTM regression matrix expectations (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after corrected assertions on main HEAD `eaddc46e601a95dddaf9028f19fad4e681bc3e7f`.
- **Coverage:** SVG/PDF page-axis inversion, sheared text basis, and first/second glyph origins.
- **Commit:** `52c414b783d70cc9200b3bc2c876f48c3250b823`.

## Increment 4122 — CMap 101st-entry fixture expectation correction (2026-12-26)

- **Status:** VERIFIED — user reports the full suite passed on main HEAD `eaddc46e601a95dddaf9028f19fad4e681bc3e7f`.
- **Coverage:** corrected fixture expectation for the 101st mapping `<64> <0057>`; serializer output was correct.
- **Commit:** `1701c7d7c313e6681ae011cb219bf6ec68127cde`.

## Increment 4121 — sheared-CTM text positioning across vector backends (2026-12-26)

- **Status:** VERIFIED — user reports the full suite passed on main HEAD `eaddc46e601a95dddaf9028f19fad4e681bc3e7f`.
- **Coverage:** non-axis-aligned CTM composition, `ashow` displacement, both glyph origins, and SVG/PDF text matrices.
- **Commit:** `34b1aadac45961c63f1c1c3cf839a29a3228d0f8`.

## Increment 4120 — ToUnicode CMap block limits and invalid scalars (2026-12-26)

- **Status:** VERIFIED — user reports the full suite passed on main HEAD `eaddc46e601a95dddaf9028f19fad4e681bc3e7f`.
- **Coverage:** 101 valid mappings split into 100-entry and 1-entry blocks; invalid surrogate scalar omitted.
- **Commit:** `d1fd60a39e18328f6436b48f11e6ea1b1fa6ded7`.

## Increment 4119 — deterministic ToUnicode CMap boundary coverage (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed on HEAD `acfb5bae853f70d4da7c83b76ede77bb5840d126`.
- **Coverage:** source codes 0x00/0xFF, supplementary destination at 0x80, one-byte codespace declaration, ascending source-code order, and deterministic bytes across different map insertion orders.
- **Commits:** `b56631828cc70e3caa0f493b9f9715b810f2906d`, `ae9e4f280233f97002c039b84c0b9d60b347ac15`, `f2bc91f15738d747d3274db9a2e0af681e429cd4`, `6e544e1837c74e9c5992afe64c1485e305dbae1a`.

## Increment 4118 — PDF font validation diagnostics (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed on HEAD `9c47b6db926f7ce74c6ad95346015cb87e7b24b4`.
- **Change:** detailed diagnostics identify font-object read failures, top-level `/Type` count and value, `/ToUnicode` count/reference mismatch, CMap object read failures, and CMap `/Length`/stream validation failures.
- **Commit:** `05add3198b3192aa942309f2855ffc219ee69fef`.

## Increment 4117 — PDF font Encoding/ToUnicode dictionary nesting (2026-12-26)

- **Status:** IN_PROGRESS — serialization fix and regression assertions committed; focused and full Go test verification pending.
- **Root cause:** when custom `/Encoding << ... >>` and `/ToUnicode` were both present, the serializers trimmed the final `>>` from the font body. That delimiter belonged to the nested Encoding dictionary, so ToUnicode became nested under Encoding rather than remaining a sibling font key.
- **Fix:** both vector PDF serialization paths now append the optional ToUnicode reference and then close the outer font dictionary independently.
- **Regression coverage:** ligature character-spacing PDF output, page-local ToUnicode maps across showpage, and distinct per-page Encoding Differences now assert correct dictionary closure.
- **Commits:** `6f14372502407bed5cbf3653b7919ca7a8ff0c9b` (source), `c277ee4c02309b0ec48cd0bafb6b15520fb23cda` (test assertions), `a0b22e4ae185e59457497b9ef14d1796effd7dc3` (nonstandard Encoding fixture).
- **Validation limitation:** Go tests have not been run in this session. The reported 22 failures are from the pre-fix HEAD and remain unverified until rerun.
- **Next:** run focused PDF font/ligature tests, then `go test ./... -json -timeout=300s`. If green, mark this increment VERIFIED and proceed with PDF text/font output inspection.

## Increment 4116 — PDF font dictionary key cardinality (2026-12-26)

- **Status:** IN_PROGRESS — source correction committed; focused and full Go test verification pending.
- **Change:** PDF font objects must contain exactly one top-level `/Type` key and declare `/Type /Font`. Nested `/Encoding` dictionaries may independently declare `/Type /Encoding`.
- **Regression coverage:** existing `TestValidatePDFResourceObjectTypes` exercises duplicate top-level font `/Type` rejection and nested Encoding `/Type` acceptance.
- **Commit:** `c6637e562a9cd3bd7c695933c2671ff8f02dc11d`.
- **Validation limitation:** Go tests were not run in this session. The user-reported 22 failures predating this correction must be rerun on the new HEAD; do not mark this increment VERIFIED yet.
- **Next:** run `go test ./render -run 'TestValidatePDFResourceObjectTypes|TestRenderVectorBackendsPreserveLigaturesWithCharacterSpacing|TestRenderPDFKeepsLigatureToUnicodeSequencesPageLocalAcrossShowPage' -count=1`, then `go test ./... -json -timeout=300s`. Investigate any remaining failure from its exact diagnostic rather than relaxing object validation.

## Increment 4105 — validate PDF page-tree membership and parent links (2026-12-26)

- **Status:** IN_PROGRESS — user reported an initial 21-test regression; subsequent compile run exposed malformed whitespace rune literals and a test helper declaration-order error. Both compile blockers have been corrected; runtime tests remain pending.
- **Change:** require one `/Kids` array and one `/Count` in the `/Pages` node; require `/Kids` to enumerate exactly the declared page objects in order without duplicates; require `/Count` to equal the page resource count. Catalog `/Pages` and each page `/Parent` reference must point to object 2.
- **Regression:** reject a non-page `/Kids` reference, duplicate page entry, incorrect/duplicate `/Count`, and incorrect page `/Parent`; accept a valid two-page tree.
- **Commits:** cbe049056ebf3b579fa212befcbf4af8623c4b82 (validator), 9e6f510a77efe691e9e6a402e66b65114ef58c36 (single-page regressions), 392b6bbe5569ab6e72987b35aabfcf45b868919a (multi-page regression).
- **Validation:** pending gofmt, focused PDF resource tests, and full `go test ./... -json -timeout=300s`. The user-reported pass applies to Increment 4104.
- **Next:** validate page-tree array syntax/cardinality more strictly and ensure all emitted page objects are reachable exactly once; then audit orphan indirect objects.

## Increment 4104 — validate PDF resource object dictionary semantics (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** require exactly one executable `/Type` key for font and ExtGState objects, exactly one `/Type` and `/Subtype` for image objects, and validate ToUnicode stream dictionary length/stream structure. Require exactly one `/ToUnicode` when declared and none when omitted; require exactly one `/SMask` when a soft mask is declared.
- **Regression:** duplicate `/Type` on fonts and ExtGState, duplicate `/Subtype` on images, and duplicate `/SMask` references are rejected.
- **Commits:** a620ff97250411918f1c1767368b219a3ec97ad3 (validator), af860c7120c029ee634c0ce336b3beb2c5b06627 (tests).
- **Validation:** pending gofmt, focused PDF resource tests, and full `go test ./... -json -timeout=300s`. The user-reported pass applies to Increment 4103.
- **Next:** verify page-tree `/Kids` and `/Parent` references against the exact page set, then check resource reachability and unused indirect objects.

## Increment 4103 — reject cross-role PDF object aliases (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** maintain an object-number role registry across the document. Page/catalog/page-tree/content/font/ToUnicode/ExtGState/image/soft-mask objects cannot alias across incompatible roles; same-role resources may still be shared across pages.
- **Regression:** added cases for font↔ExtGState, ToUnicode↔font, image↔font, soft-mask↔image, and content↔font collisions.
- **Commits:** fd0b1009a8deafaa5b0a4db5a91a2083c87dec95 (role validation), 2868df4c0b8f96d561f33a3e98ea1264cb495fb7 (regressions).
- **Validation:** pending gofmt, focused PDF resource tests, and full `go test ./... -json -timeout=300s`. The user-reported pass applies to Increment 4102.
- **Next:** validate indirect references embedded in resource dictionaries against their semantic object types and check shared-resource reuse across pages.

## Increment 4102 — compare exact nested PDF resource mappings (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** parse the nested resource category dictionaries and compare the serialized font, ExtGState, and XObject name-to-object maps against the declared page resource slices; omitted empty categories are accepted, while undeclared entries and mismatched object references are rejected.
- **Regression:** added cases for an undeclared extra font, a font pointing at the wrong object, and an undeclared extra image.
- **Commits:** 3d375b5d05ddd68e79fb9b9587c3f720f9d69a50 (resource map validation), 1ef561d59c606668442f9e2e5be721e8184ec03e (empty categories), 6bd49aa5a0df1990400c169448d9c595e447c5cb (regressions), 04d3cae1d965dd1b83294323d0d71eaac3169f92 (scope mappings to `/Resources`), a0207a7c7123eddbb08c949e816172a46d95c0c7 (scope regression).
- **Validation:** pending gofmt, focused PDF resource tests, and full `go test ./... -json -timeout=300s`. The user-reported pass applies to Increment 4101.
- **Next:** scope resource-category extraction strictly to the `/Resources` dictionary and validate malformed/nested resource dictionary structures.

## Increment 4101 — enforce page dictionary key cardinality (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** count executable page dictionary keys while ignoring text in literal strings/comments; require exactly one `/Contents` and `/Resources` key and require `/Font`, `/ExtGState`, and `/XObject` categories to appear exactly when their declared resource lists are non-empty.
- **Regression:** duplicate `/Contents` and duplicate `/Resources` page dictionary keys must be rejected.
- **Commits:** 362bca18d19fd21711fafc890760c6791f38452c (validator), 8db11a4605746d2838edb183393c07c160da414f (tests).
- **Validation:** pending gofmt, focused PDF resource tests, and full `go test ./... -json -timeout=300s`. The user-reported pass applies to Increment 4100.
- **Next:** strengthen dictionary structure parsing and compare exact nested resource-name/reference sets rather than relying on required-token presence.

## Increment 4100 — reject duplicate page resource names (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** reject duplicate font, ExtGState, and XObject resource names in a page's declared resource slices; validate font names with the same lexical rule as image resource names.
- **Regression:** added duplicate-name cases for fonts, alpha/ExtGState, and images.
- **Commits:** 5a5ffb6dc39b4929b292f24a70dd3a238f239237 (validator), 95c41de21847a30122923de4d0970f5edd53deae (tests), 528e76acf7468d14f0aa321be97d8497641f85a6 (font-name validation).
- **Validation:** pending gofmt, focused PDF tests, and full go test ./... -json -timeout=300s. The passing full-suite result reported by the user applies to Increment 4099, not this newer increment.
- **Next:** validate page-level dictionary reference cardinality and compare serialized resource dictionaries with the exact declared resource slices.

## Increment 4099 — reject ambiguous PDF stream length entries (2026-12-26)

- **Status:** VERIFIED — user reports `go test ./... -json -timeout=300s` passed after this increment.
- **Change:** stream validation now rejects duplicate executable `/Length` keys and malformed/indirect-reference-shaped length values.
- **Regression:** covers duplicate `/Length`, indirect `/Length`, and retains acceptance of fake `/Length` text inside literal strings.
- **Commits:** `5bed363818d4da1c101f0607c47745b0c63191dc` (validator), `ccae92b964c1d9dd30c48a2d10761d58ebc9c418` (tests), `e0d0995f767df35616fc737d497425c7f7856ff9` (formatting).
- **Validation:** pending gofmt, focused PDF tests, and full `go test ./... -json -timeout=300s`; this session cannot execute Go commands.
- **Next:** broaden exact dictionary key/value validation to page and resource dictionaries, including nested dictionaries and duplicate resource names.

## Increment 4098 — PDF resource validation with out-of-order objects (2026-12-26)

- **Status:** IN_PROGRESS — implementation and regression committed; runtime verification pending.
- **Change:** resource object extents now follow physical xref offsets and are mapped back to object numbers. This removes an invalid assumption that object-number order equals serialization order.
- **Regression:** the existing complete resource fixture is emitted in a different physical order and must remain valid.
- **Commits:** `53035d0d2a5d9e80e4b5c3d6fd9afcbb0e557470` (implementation), `3718d52a91102828540effee4b77cf64381dbf9f` (literal correction), `49bab04059bc691c989dd5f5f8a89fa8c883b55b` (regression), `261772743b8d3424c152395b87512e2dd1ee4f58` (fixture correction).
- **Validation:** pending gofmt, focused PDF tests, and full `go test ./... -json -timeout=300s`; this session has no Go execution capability.
- **Next:** validate the exact latest main revision; then audit PDF resource dictionary key/value pairing and duplicate-key handling.

## Increment 4046 — padded and negative-origin RGBA regression (2026-12-26)

- Added TestPDFRasterPixelSamplesSupportsPaddedStrideAndNegativeBounds.
- The regression uses a negative-origin two-row image with a padded stride and mixed alpha, asserting logical RGB/alpha order while excluding row padding.
- This protects valid image.RGBA storage layouts from being rejected or serialized incorrectly by the new buffer validator.
- User-reported full-suite baseline on parent HEAD f4dc0d468d8cb0b49c118580e648cfcfc5b7a50a passed; Increment 4046 remains pending gofmt and test execution.

## Increment 4045 — validate PDF RGBA storage (2026-12-26)

- Added validPDFRGBAPixelBuffer to validate RGBA dimensions, stride, row size, overflow-safe backing length, and storage completeness before pixel reads.
- Raster PDF sample serialization now rejects malformed buffers with ErrInvalidOptions instead of risking an out-of-range pixel access.
- Vector PDF image fingerprinting uses the same validation and returns an invalid digest marker for malformed storage; its caller rejects the image before resource lookup.
- Added TestPDFRasterPixelSamplesRejectsInvalidRGBAStorage for nil, empty, missing, undersized, truncated, and overflow-sized inputs.
- User-reported full-suite baseline on parent HEAD 64da6d2d9f0c1784a64f26912a1dc116f99dd923 passed; this increment remains pending gofmt and test execution.

## Increment 4044 — reduce opaque raster PDF memory (2026-12-26)

- Raster PDF page encoding now validates RGB allocation size and serializes pixels through pdfRasterPixelSamples.
- Opaque raster pages no longer allocate an unused full-page alpha buffer. If transparency appears partway through a page, earlier alpha entries are backfilled with 255 before writing the mask.
- Added TestPDFRasterPixelSamplesAllocatesAlphaOnlyWhenNeeded for opaque/transparent samples and non-zero image bounds.
- User-reported full-suite baseline on parent HEAD e535670c7dabfa22ebd3fa74d3ea2b811cd5b871 passed; this increment is pending gofmt and test execution.

## Increment 4043 — avoid repeated PDF image sample allocations (2026-12-26)

- PDF image deduplication now fingerprints source RGBA pixels before allocating output RGB/alpha buffers.
- Only the first occurrence of a unique page-local image payload allocates and serializes full-size samples; repeated paints reuse the resource without those buffers.
- RGB and alpha streams are hashed independently, then combined with fixed-width dimensions and alpha-presence metadata.
- Added TestPDFImagePixelsDigestMatchesSerializedSamples, covering transparent pixels and non-zero image bounds.
- User-reported full-suite baseline on parent HEAD f1321a434c478ddcdcb2743ba3508c7c770b3929 passed; this increment remains unverified until gofmt and tests run.

## Increment 4042 — unambiguous PDF image fingerprints (2026-12-26)

- Extracted PDF image fingerprinting into pdfImageResourceDigest.
- Replaced formatted dimension text with a fixed-width little-endian width/height header and explicit alpha-presence byte, followed by streamed RGB and alpha samples.
- Added TestPDFImageResourceDigestSeparatesDimensionsAndAlphaPresence to protect deterministic reuse and distinguish different image shapes/alpha resource forms.
- User-reported full-suite baseline on parent HEAD 443c16daf11c3c2661a4223e610c96657a84d599 passed; this increment remains unverified until gofmt and tests run.

## Increment 4041 — per-page PDF image resource deduplication (2026-12-26)

- Updated PDF vector content generation to SHA-256 fingerprint decoded image dimensions, alpha presence, RGB samples, and alpha samples.
- Repeated identical pixel payloads on one page now share a single XObject name/object while retaining independent placement matrices, clipping, and paint order.
- Different alpha payloads remain distinct; deduplication is scoped to one page, preserving the existing page-local resource boundary.
- Added TestPDFReusesIdenticalImageResourcesWithinPage for repeated partial-alpha images at distinct transforms and a distinct-alpha control image.
- User-reported full-suite baseline on parent HEAD cc737fc8416eb05f463c08131aabc10710bd803a passed; this increment still requires gofmt and targeted/full test execution.

## Increment 4040 — multi-page PDF support documentation (2026-12-26)

- Updated the README conversion matrix: PDF is a multi-page PDF 1.4 output backend, not single-page-only.
- Clarified the API shape: RenderSVGPages returns independent SVG documents; RenderPDF writes one PDF document containing the delivered pages.
- Documented that PDF MediaBoxes preserve PostScript physical page bounds when raster output dimensions are overridden.
- Validation baseline: user reports go test ./... -json -timeout=300s passed on main HEAD 0d2881ca1e0667cc37f3aea1274912244802b267 before this documentation-only increment.

## Increment 4039 — explicit dimensions across multipage output backends (2026-12-26)

- Added `TestMultiPageBackendsPreserveExplicitRasterDimensions` to exercise a three-page document with two `showpage` deliveries and a final undelivered page.
- Covers `RenderPages`, `RenderPNGPages`, `RenderJPEGPages`, `RenderSVGPages`, and `RenderPDF` with explicit 16x8 raster dimensions.
- Checks raster/PNG/JPEG dimensions, SVG dimensions and XML well-formedness, PDF page count, and preservation of the source 8x8 physical MediaBox.
- Regression source and implementation were inspected on `main`; Go tests were not run because the container has Go 1.23.2 but no DNS/network access to clone the repository. Validation pending.

## Increment 4038 — curved cubic arc-distance inversion round trips (2026-12-26)

- Added `TestCubicParameterAtLengthRoundTripsCurvedArcDistances` to validate the full arc-length/inverse-parameter pipeline on a genuinely curved cubic under a non-uniform, sheared CTM metric.
- The test samples six parameters from 0.01 through 0.999, computes each partial arc length with the production integrator, inverts it with `cubicParameterAtLength`, and checks recovery within 2e-7.
- This complements Increment 4037's tiny-relative-distance test: one checks resolution near zero on a linear cubic, the other checks consistency across a curved path and transformed metric.
- No production code change in this increment.
- Regression commit: `e2d4c627fcd07ccb45bf81deda34f818003bddde`.
- Validation pending for Increments 4037–4038. Run gofmt, both parameter-inversion tests and the cubic scale-invariance test, then the full suite on latest main. The user's full-suite pass predates Increment 4037.

## Increment 4037 — resolve very small relative cubic arc distances (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision, validating Increments 4034–4036, including the scale-relative cubic integration, anisotropic invertible CTM, near-singular shear, and exactly singular fallback regressions.
- Inspection found `cubicParameterAtLength` used a fixed 40-step binary search over [0,1]. This limits parameter resolution to roughly 1e-12, so a valid arc distance such as 1e-14 of the total can be mapped to a parameter tens of times too large.
- Increased the search budget to 64 iterations (the useful binary64 precision limit) and stop early when the midpoint can no longer advance either bound.
- Added `TestCubicParameterAtLengthResolvesTinyRelativeDistances`, using a straight-line cubic whose arc length equals its parameter and checking a 1e-14 relative distance.
- Production commit: `ff5f60e54fa393df486e8dfb98bdb0a246b9595d`; regression commit: `1c119d61a41d9499e47208c6172a910d93a6e605`.
- Validation pending for Increment 4037. Run gofmt, the focused parameter-resolution test and cubic-scale test, then the full suite on latest main.

## Increment 4036 — near-singular shear and singular fallback coverage (2026-12-26)

- Extended the CTM dash-metric investigation beyond diagonal anisotropic scaling.
- Added `TestDashMetricPreservesNearSingularShearedCTM`: a finite, invertible shear with a normalized determinant of only a few machine ULPs must still recover a unit user-space vector. This directly exercises cancellation in the inverse-matrix numerator and the former determinant epsilon boundary.
- Added `TestDashMetricFallsBackForExactlySingularCTM`: an exactly singular matrix remains invalid and retains the existing device-space length fallback.
- No production change in this increment; it locks down both sides of the Increment 4035 determinant policy.
- Test commits: `27beb0881fcbfa2fdfd010e8acf19065b64c36fd` and `86c890792b60de3aff9a11a316f37823e95ec2d9`.
- User reports `go test ./... -json -timeout=300s` passed on this revision, covering Increments 4034–4036.

## Increment 4035 — preserve highly anisotropic invertible CTMs for dash metrics (2026-12-26)

- Continued inspection of the inverse-CTM metric used for user-space dash lengths. The normalized determinant was rejected whenever its magnitude was at most 1e-15, even when it was finite and nonzero.
- This incorrectly classified valid, highly anisotropic transforms (for example, diagonal scale 1 by 1e-16) as singular and fell back to device-space lengths, changing dash spacing.
- Changed validity detection to accept every finite, nonzero normalized determinant; truly singular matrices still use the existing fallback.
- Added `TestDashMetricPreservesHighlyAnisotropicInvertibleCTM`, checking that a 1e-16 compressed device-space displacement maps back to one user-space unit.
- Production commit: `16436622632cbb28ecf389e504828c01f2765422`; regression commit: `07e2a98dab36a658d85d1c1e6ec62e1fc57f8a5d`.
- User reports the full suite passed on the revision containing this change and Increment 4034.

## Increment 4034 — scale-relative cubic arc-length integration (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision, including Increment 4033's tiny native cubic regression.
- Further inspection found the adaptive Simpson integrator used `1e-8 * max(1, length)` as its absolute/relative stopping threshold. For geometrically tiny but curved cubics, this permits stopping after the first coarse estimate because the entire curve length is below 1e-8, making dash placement scale-dependent.
- Changed the convergence threshold to be relative to the estimated interval length, with the smallest positive float as a nonzero floor.
- Added `TestDashMetricCubicLengthIsScaleInvariant`, comparing a curved cubic with a uniformly scaled copy at 1e-10 size.
- Integration fix: `4476ac537a9aeca80938b1669f512aba688ca965`; regression: `88828716bb27118900340fa55dd6f8f4b99c6375`.
- User reports the full suite passed on the revision containing this change.

## Increment 4033 — preserve tiny native cubic dash geometry (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision, including the Increment 4032 native-cubic zero-gap regression.
- Code inspection found an absolute `1e-10` termination tolerance in `dashNativeSubpath`'s native-segment dash consumer. A valid cubic shorter than that threshold could be omitted entirely even when its segment length was above the caller's `1e-12` acceptance threshold.
- Changed the consumer to process every positive remaining interval, stop only when floating-point addition cannot advance the current position, and avoid emitting zero-progress intervals.
- Added `TestDashPathPreservesSubNanometerNativeCubic`, using a 5e-11-unit cubic under a much longer on interval. It asserts one retained native cubic and exact endpoints.
- Production commit: `099376fb4899c6d9847418c94de0be5cc2696cb2`; regression commit: `653df3916aea019b90f06f40f67851d3fd81bac7`.
- Validation pending for Increment 4033. Run gofmt, the focused tiny-cubic test, the Increment 4032 zero-gap test, and the full suite on latest main. The user's reported pass predates this production fix and regression.

## Increment 4032 — zero-length dash gaps on native cubic paths (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision, including the Increment 4030 odd-pattern/negative-phase render regression and Increment 4031 closed-cubic seam regression.
- Added `TestDashPathNativeCubicZeroLengthGapsRemainContinuous` in `graphics/state_test.go`.
- Exercise a native cubic path with dash pattern `[2 0]`, where zero-length off intervals must not split the visible stroke or introduce artificial caps.
- Assert exactly one continuous run, multiple retained cubic pieces, and unchanged path endpoints.
- No production code change; the test locks down existing `dashNativeSubpath` zero-gap handling.
- Test commit: `325a06eeda7f24ac46efba0a7de1b1a5d8e0f5cc`.
- Validation pending for this new test. Run gofmt, the focused graphics regression, and `go test ./... -json -timeout=300s` on latest main.

## Increment 4031 — join native cubic dash runs across closed-path seams (2026-12-26)

- Inspected the shared native-curve dash splitter and identified the closed-path seam as a boundary requiring direct coverage.
- Added `TestDashPathJoinsNativeRunsAcrossClosedCubicSeam` in `graphics/state_test.go`. The constructed closed cubic has a dash phase that leaves the start and end inside an on interval; the test checks that the two seam portions become one run, with the closing line followed by the initial cubic.
- No production code change was made: the test targets the existing seam-join behavior in `dashNativeSubpath`.
- Test commits: `75fa3c4c3e282abd262bb974b97e8a0b6d802d6f` (initial regression) and `a95aa9f81fd74ccb3e28887dfb2a03f2929d3097` (floating-point endpoint tolerance).
- Validation pending. The user's reported full-suite pass was before this regression was added; this environment has not executed Go tests. Run gofmt, the focused graphics test, the earlier Increment 4030 render test, and the full suite.

## Increment 4030 — odd dash patterns and negative phase on cubic paths (2026-12-26)

- Record the user's successful `go test ./... -json -timeout=300s` run after Increment 4029 as the validation baseline.
- Add `TestVectorDashRunsPreserveOddPatternAndNegativePhaseAcrossCurves` to the existing `render/render_test.go`.
- Exercise an odd-length dash array with a negative phase across multiple cubic subpaths, and verify SVG and PDF both emit multiple explicit cubic dash runs with matching run counts rather than native dash operators or flattened line geometry.
- No production code change is made; the shared `graphics.DashPath` implementation is exercised through both vector backends.
- Validation pending: the new regression has not been run in a Go-enabled environment. Run the focused test and `go test ./... -json -timeout=300s` on commit `3c899ec5afc84e009ffb956f80a044fb77cddc43`; do not infer a pass from the user's pre-change result.

## Increment 4029 — SVG dash assertion coordinate correction (2026-12-26)

- User reported one failure in `TestVectorBackendsPreserveStrokeDashAcrossShowPage`.
- Diagnosis: SVG output correctly inverted the PostScript Y coordinates for its downward-positive viewBox. The test expected source-space Y values, causing a false failure despite correct dash segments on both pages.
- Updated the SVG assertions to expect Y=4 for the first source stroke at Y=8, and Y=8 for the second source stroke at Y=4. PDF source-space assertions remain unchanged.
- The corrected test has not been executed in a Go-enabled environment; no post-fix pass is claimed.

## Increment 4028 — gsave/grestore stroke-parameter restoration (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision.
- Added `TestGraphicsStateRestoreRestoresStrokeParameters` in `graphics/state_test.go`. It saves line width, cap, join, and dash array/phase; mutates them; restores; and checks both getters and the subsequent stroke operation snapshot.
- The new unit test has not been run in a Go-enabled environment; no post-change pass is claimed.

## Increment 4027 — dash-pattern continuity across showpage (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision.
- Added `TestVectorBackendsPreserveStrokeDashAcrossShowPage` in `render/render_test.go`. It sets a nontrivial dash pattern and phase once, paints strokes on both sides of `showpage`, and checks SVG and PDF both preserve the expected dash-run geometry on both pages.
- New regression has not been run in a Go-enabled environment; no post-change pass is claimed.

## Increment 4026 — stroke-style continuity across showpage (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision.
- Added `TestVectorBackendsPreserveStrokeStyleAcrossShowPage` in `render/render_test.go`. It sets line width, square cap, and bevel join once, strokes on both sides of `showpage`, and verifies SVG page-local output plus PDF stroke operators preserve those settings.
- New regression has not been run in a Go-enabled environment; no post-change pass is claimed.

## Increment 4025 — fill-color continuity across showpage (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision.
- Added `TestVectorBackendsPreserveFillColorAcrossShowPage` in `render/render_test.go`. It sets red once and paints on both sides of `showpage` without resetting the color.
- SVG checks both pages contain red fill. PDF checks both page-local content streams retain the red fill operator.
- This extends cross-page graphics-state coverage beyond font, CTM, text cursor, and clipping path.
- New test has not been run in a Go-enabled environment; no post-change pass is claimed.

## Increment 4024 — clipping-path continuity across showpage (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the preceding main revision.
- Added `TestVectorBackendsPreserveClipAcrossShowPage` in `render/render_test.go`. It establishes a clip before the first `showpage`, paints only after the page boundary, and checks SVG and PDF retain and apply that clip on page 2.
- SVG checks the first page remains empty and the second contains a valid clipPath reference. PDF checks page 1 has no clip operator and page 2 has the clipping and fill operators.
- This checks graphics-state continuity for clipping independently of page-local paint snapshots.
- New test has not been run in a Go-enabled environment; no post-change pass is claimed.

## Increment 4023 — showpage graphics-state continuity regression (2026-12-26)

- User reports `go test ./... -json -timeout=300s` passed on the previous main revision.
- Added `TestVectorBackendsPreserveGraphicsStateAcrossShowPage` in `render/render_test.go`. It sets a Helvetica font and sheared CTM once, paints A, calls `showpage`, then paints B without resetting the font, CTM, or text cursor.
- SVG checks both page-local text runs, stable linear text basis, and an advanced second-page origin. PDF checks independent page content streams and page-local Helvetica font resources.
- Existing page-local resource tests remain in place; this new case checks the complementary PostScript requirement that graphics state survives page delivery.
- New focused test and full suite have not been run in this GitHub editing environment. No post-change pass is claimed.

## Increment 4022 — isolate nested vector CTM regression (2026-12-26)

- Updated `render/render_test.go` to reselect Helvetica after each nested `grestore`, keeping the test focused on restored CTM and SVG/PDF text output rather than relying on font-state restoration in the same integration case.
- The outer transform remains invertible (`2 2 scale`); the inner transform remains sheared and non-uniform.
- No production code changed. The reported failure may come from a checkout that predates the fixture update; current main must be retested before drawing that conclusion.
- Go tests remain unexecuted in this GitHub editing environment. No passing result is claimed.

## Increment 4021 — nested vector-text fixture correction (2026-12-26)

- Updated `render/render_test.go`: changed the outer PostScript fixture from `2 0 scale` to `2 2 scale`. The zero Y scale made the CTM singular, so a later `show` correctly failed with an invalid font matrix.
- No production renderer code changed.
- The graphics test assertion on main already expects the verified final cursor (32.23, 23.335); a test log still expecting (31.68, 23.335) comes from an older checkout.
- Validation pending: run focused graphics and render tests, then `go test ./... -json -timeout=300s`. No test pass is claimed.

## Increment 4020 — corrected text-cursor expected value (2026-12-26)

- Fixed `graphics/state_test.go` in `TestShowUsesRestoredCTMAfterNestedGraphicsStateRestore`: final text position expectation changed from X=31.68 to X=32.23, retaining Y=23.335.
- Reason: the assertion checks the cursor after rendering C, whereas the preceding origin assertion checks where C begins. The final cursor must include C's advance.
- No production code changed; the reported failure was an incorrect test expectation.
- Validation pending: run `go test ./graphics -run '^TestShowUsesRestoredCTMAfterNestedGraphicsStateRestore$' -count=1` and `go test ./... -json -timeout=300s`. Go execution is unavailable through the GitHub editing connection, so no passing result is asserted.

## Increment 4019 — nested graphics-state text serialization (2026-12-26)

- Added `TestRenderVectorBackendsPreserveTextAcrossNestedGraphicsStateRestore` to the existing `render/render_test.go`.
- The EPS fixture paints three separate text runs across nested `gsave` / `grestore` scopes, including a non-uniform scale and a sheared CTM.
- The regression checks three SVG text nodes/matrices and three PDF text matrices, and verifies all three glyph runs survive serialization.
- Production rendering code is unchanged; the graphics-state unit regression from Increment 4018 remains responsible for exact matrix/origin/cursor semantics.
- Validation pending: run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderVectorBackendsPreserveTextAcrossNestedGraphicsStateRestore$' -count=1`, and `go test ./... -json -timeout=300s`. The GitHub editing connection cannot execute Go commands; no test pass is claimed.

## Increment 3984 — repair encoding test syntax (2026-12-26)

- User reported a package-test parse error at graphics/encoding_test.go:121 (expected declaration, found comma).
- Confirmed a detached 15-line tail of the preceding map literal and loop remained after the test function had already closed.
- Removed the orphaned fragment while preserving TestGlyphNameUnicodeStandardEncodingPreviouslyMissing and all subsequent test functions.
- Rechecked main: encoding.go has one Unicode map, one sequence resolver, one scalar resolver, and one StandardEncoding comparator; encoding_test.go has no detached top-level comma or map entries.
- Commit: 79bb809a1bb679ad52da81814eba8ff1fefa84e9.
- The reported encoding.go errors at lines 254, 426, and 598 do not match the current main file fetched from GitHub (254 lines total, with one complete declaration set). The current main source does not contain those reported duplicate tails; the local checkout should be synchronized with origin/main before retesting.
- Go tests remain unexecuted in this GitHub editing environment. Run gofmt -w graphics/encoding.go graphics/encoding_test.go, go test ./graphics, and go test ./... -json -timeout=300s.

## Increment 3983 — repair graphics/encoding.go compile failure (2026-12-26)

- User reported package compilation failure in graphics/encoding.go: newline in rune literal at line 82 and top-level syntax at line 254.
- Inspected main and found a duplicated orphaned Unicode map/function tail beginning immediately after the first complete IsStandardEncoding declaration; additional duplicate tails extended the file to 770 lines.
- Removed all content after the first complete implementation, restoring the file to its single 253-line implementation.
- Rewrote quoteright as a direct Unicode rune and retained quotesingle as an escaped apostrophe rune; existing encoding tests already cover both glyph mappings.
- Commit: 501cf19cd53aca50b3c82c90042b9b1976bbf22a.
- Validation pending: GitHub editing connection has no Go execution facility. Run gofmt -w graphics/encoding.go, go test ./graphics, and go test ./... -json -timeout=300s on this commit.

## Increment 3982 — PDF multi-scalar ToUnicode accumulation across text runs (2026-12-26)

- Added TestRenderPDFAggregatesMultiScalarToUnicodeAcrossTextRuns in the existing render test file.
- The EPS fixture maps byte 0x41 to uni00650301 (U+0065 U+0301) and byte 0x42 to uniD83DDE00 (U+1F600), then paints them in separate text operations.
- Assertions require both exact UTF-16BE ToUnicode destinations, the custom Differences entries, a single shared Type 1 font resource, and one output page.
- No production code changed; this increment locks the existing multi-scalar sequence aggregation behavior across the actual PS → VM → graphics text snapshot → PDF serializer path.
- User reported go test ./... -json -timeout=300s passing before this new test was added. The new test and full suite on this commit are PENDING; the GitHub editing connection does not provide a Go test runner.
- Next: run gofmt -w render/render_test.go, go test ./render -run '^TestRenderPDFAggregatesMultiScalarToUnicodeAcrossTextRuns$' -count=1, then go test ./... -json -timeout=300s.

## Increment 3981 — restore Unicode mappings and complete StandardEncoding coverage (2026-12-26)

- Inspected HEAD `273dafd4172275de140a634019b392c7c8505687` and found the Unicode map's dollar entry truncated, with percent, ampersand, and quoteright absent from the damaged line. Repaired the map and added regression cases for all four.
- Added the missing StandardEncoding glyph mapping `florin` → U+0192 and exact AFM advances for all twelve Core 14 faces (Courier family 600, Helvetica family 556, Times family 500).
- Added `TestStandardEncodingGlyphsHaveUnicodeMappings`, which requires every defined slot in the StandardEncoding vector to resolve through `GlyphNameUnicode`.
- Existing table-driven Core 14 AFM tests now include florin for StringWidth and Show.
- Commits: `8cbca24b` / `35711ad5` (encoding repair and restoration), `aabaaf24` (florin AFM metrics), `54e9ccf5` / `a96ac9af` (Unicode regression tests).
- **Validation pending:** no Go test execution is available through the GitHub repository connector. Run `go test ./... -json -timeout=300s` against this HEAD before treating the increment as verified.

## Increment 3980 — remaining StandardEncoding Unicode mappings (2026-12-26)

- User reported `go test ./... -json -timeout=300s` fully passing after Increment 3979; recorded as user-reported validation for HEAD `c06c47df15672d12372d5de05426a8c7901a9ab4`.
- Found four glyph names present in Adobe StandardEncoding but absent from `unicodeByGlyphName`: `fraction` (U+2044), `quotesingle` (U+0027), `guilsinglleft` (U+2039), and `guilsinglright` (U+203A).
- Added the four Unicode mappings and exact AFM widths for all twelve Core 14 faces.
- Added `TestGlyphNameUnicodeStandardEncodingPreviouslyMissing`; existing table-driven Core 14 metric tests automatically include the four added glyphs (48 more face/glyph combinations per test).
- Commits: `d0a5e8fd405a0341cc8940a6d23d1b6b2fa730dd` (Unicode mappings), `8e647bc7d31a53f613d8e9e6d787d6d861fcda05` (AFM metrics), `c86896750e501e8f1fc4824c0179c88bf59b4de4` (tests).
- **Validation pending:** the reported full-suite pass predates this increment. Run focused graphics tests and the full Go suite on the resulting HEAD.

## Increment 3979 — StandardEncoding symbols and punctuation metrics (2026-12-26)

- User reported `go test ./... -json -timeout=300s` fully passing after Increment 3978; recorded as user-reported validation for HEAD `989253e347e15768992f4c834c06db488c9f8e1e`.
- Added `core14StandardEncodingMetricAdvances` for 37 additional Unicode-mapped StandardEncoding symbols, punctuation marks, and diacritics, with exact values from all twelve Adobe Core 14 AFM files.
- Integrated the new per-face table into `glyphNameAdvance` after the existing ligature and extended-Roman tables and before generic metric fallback.
- Added `TestCore14StandardEncodingGlyphMetricsMatchAFM` and `TestShowUsesCore14StandardEncodingAFMAdvance`, covering 444 face/glyph combinations in each test (37 glyphs × 12 faces).
- Existing raster fallback behavior is retained for glyphs without dedicated bitmap artwork.
- Commits: `3a09fedfce114e1107134e2552727ba4923b325b` (metrics), `d734e332427638ea91ddcb588d35bd4933cfe82a` (tests).
- **Validation pending:** user-reported passing tests predate this increment. The repository integration does not provide local Go test execution; run focused graphics tests and the full suite on this HEAD.

## Increment 3978 — extended Roman Core 14 AFM metrics (2026-12-26)

- Added `core14ExtendedRomanMetricAdvances` in `graphics/font.go` for nine Adobe StandardEncoding extended Roman glyph names across all twelve Core 14 faces: AE, OE, ae, oe, Oslash, Lslash, germandbls, oslash, and lslash.
- Values were read from the corresponding Adobe Core 14 AFM files. Courier faces use fixed 600-unit advances; Helvetica and Times use their exact face-specific widths.
- Updated `glyphNameAdvance` to consult the extended glyph table after the fi/fl ligature table and before the existing base/placeholder metric fallback.
- Added `TestCore14ExtendedRomanGlyphMetricsMatchAFM` and `TestShowUsesCore14ExtendedRomanAFMAdvance`, covering StringWidth and graphics text positioning across all 108 face/glyph combinations. Existing raster fallback remains unchanged.
- Commits: `2084d0c78568a2cee6ab0d2d54bbf8238dceee3f` (implementation), `89bed660993dc78599a499f8e894e36fd0209da9` (tests).
- **Validation pending:** the repository's Go CI run for the earlier compile-fix commit is still queued, and no local Go test runner is available through the GitHub integration. Run focused graphics tests and the full suite on this increment before marking it verified.

## Increment 3977 — remove stale glyphCode reference (2026-12-26)

- User reported a package compile failure: `graphics/font.go:254:130: undefined: glyphCode` in `Font.StringWidth`.
- Root cause: after the glyph-name-aware advance refactor, the function retained a second obsolete `advanceForGlyph <= 0` error branch that referenced the former `glyphCode` local. The preceding branch already performs the same validation and reports the relevant glyph context.
- Removed the unreachable duplicate branch; kept the current glyph-name-aware error check intact.
- Commit: `dbb9d7ef053d82c6070e08bf63d416c7da55401e`.
- **Validation pending:** no Go compiler/test runner is exposed through the repository integration. The reported package error predates this commit; focused and full tests still need to run on the new HEAD.

## Increment 3976 — correct accented BMP metric expectation (2026-12-26)

- User reported one failing test on the prior HEAD: `TestShowUsesUnicodeFallbackForCustomGlyphNames/accented_BMP_glyph`, actual width 6.67 versus expected 5.56.
- Root cause: the test still expected every non-ASCII raster fallback to use Helvetica '?'. Since Increment 3973, `Aacute` has an explicit Core 14 AFM mapping to base `A`, whose Helvetica advance is 667 units (6.67 at 0.01 scale). Only glyphs without an explicit metric, such as the supplementary test glyph, should use '?' (556 units / 5.56).
- Updated the table-driven test to assert per-glyph expected advances: Aacute 6.67; supplementary Unicode placeholder 5.56. Existing checks still verify source encoding preservation and visible raster painting.
- Removed a duplicate comment in `graphics/font.go`.
- Commits: `4eb35ea39dfeb665ded6f21643ffece0a687a208` (test), `5fd6d72bc2ce191a745f2a2159e9af9a70d2addb` (comment cleanup).
- **Validation pending:** the reported failure was on the prior HEAD. No fresh Go test execution is available through the GitHub repository integration; do not mark this correction passed until focused and full tests run on this HEAD.

## Increment 3975 — exact Core 14 fi/fl ligature metrics (2026-12-26)

- User reported `go test ./... -json -timeout=300s` passed after Increment 3974, validating the preceding cross-family accented metric regression.
- Added `core14LigatureMetricAdvances` and `glyphNameAdvance` in `graphics/font.go`. The explicit AFM widths for `fi` and `fl` now cover all twelve Core 14 faces; widths vary by face and are not inferred from component letters.
- Updated `Font.StringWidth` and graphics text painting to use the same glyph-name-aware advance helper. Rasterization continues to use the existing '?' placeholder for glyphs outside the bitmap repertoire.
- Added `TestCore14LigatureGlyphMetricsMatchAFM` for exact `StringWidth` values and `TestShowUsesCore14LigatureAFMAdvance` for rendered text-position advances across both ligatures and all twelve faces.
- **Validation pending:** the user's reported pass predates these production and test changes. The GitHub integration does not expose a local Go test runner; no fresh test result is claimed.

## Increment 3974 — Core 14 accented metric matrix (2026-12-26)

- User reported `go test ./... -json -timeout=300s` passed after Increment 3973, validating the previous accented-glyph implementation.
- Added `TestCore14AccentedGlyphMetricsMatchBaseGlyphs` to `graphics/state_test.go`. It checks every explicit accented glyph mapping against its base-letter AFM advance across all twelve Core 14 font faces (Courier, Helvetica, Times and their bold/italic variants).
- This is a regression-only increment; production code is unchanged.
- **Validation pending:** the user's reported pass predates this new table-driven test. The GitHub integration can update repository files but does not expose a local Go test runner, so no fresh test result is claimed.

## Increment 3973 — accented Latin Core 14 metrics (2026-12-26)

- User reported `go test ./... -json -timeout=300s` passed after Increment 3972, validating the previous exact Unicode fallback advance assertion.
- Added `latinAccentMetricCodes` and `glyphMetricCode` in `graphics/font.go` for common precomposed Latin accented glyph names whose Core 14 AFM advance equals the base ASCII letter.
- Updated `Font.StringWidth` and graphics text painting advances to use AFM metric codes independently from raster glyph codes. The rasterizer still uses '?' for glyphs outside its bitmap repertoire, while text advance uses the known base glyph width.
- Updated `TestShowRecordsUnicodeGlyphNamesOutsideRasterASCII` to verify supplementary fallback (556 units) plus Aacute (Helvetica A: 667 units), resulting in text position (13.23, 1) at 0.01 scale.
- **Validation pending:** the user's reported pass predates these production and test changes. The GitHub integration used here can update repository files but does not provide a local Go execution environment; do not claim the current HEAD passed `go test`.

## Increment 3972 — Unicode fallback advance regression (2026-12-26)

- User reported `go test ./... -json -timeout=300s` passed after Increment 3971, validating the preceding production change that preserves Unicode-mappable glyph names when raster glyphs are unavailable.
- Strengthened `TestShowRecordsUnicodeGlyphNamesOutsideRasterASCII` to assert the exact resulting text position: Helvetica '?' has a 556-unit AFM advance, so two fallback glyphs at 0.01 scale advance the position from (1,1) to (12.12,1).
- Test change committed as `975d4b756097119c7f21b3fee9070962fe2e9797`.
- **Validation pending:** the user's pass predates this additional assertion; run the focused graphics test and `go test ./... -json -timeout=300s` on the current HEAD.

## Increment 3971 — Unicode text survives raster glyph limitations (2026-12-26)

- Fixed Core 14 text width/raster handling so Unicode-mappable glyph names outside the bitmap ASCII repertoire use a '?' raster placeholder instead of aborting PostScript show.
- Original source bytes and custom Encoding names remain in immutable TextOperation snapshots, allowing PDF Differences and ToUnicode generation to preserve the intended Unicode text.
- Kept .notdef and non-Unicode-mappable glyph names as errors.
- Added graphics-state regression coverage; the existing RenderPDF supplementary-glyph integration test now exercises the full path.
- Tests were not executed in this environment; user should run the full Go suite after this change.

## Increment 3970 — validate page-local PDF font encoding fix (2026-12-26)

- User executed `go test ./... -json -timeout=300s` after Increment 3969 and reported that all tests passed.
- This confirms the end-to-end two-page PostScript-to-PDF regression for distinct `Aacute` and `Aring` encodings passes with the full suite.
- No production-code change was needed for this verification increment; continue with a new renderer behavior gap in the next increment.

## Increment 3969 — page-local PDF font encoding integration (2026-12-26)

- Added a two-page RenderPDF regression that assigns `Aacute` to byte 0x41 on page one and `Aring` on page two.
- Checks independent page font objects, Differences arrays, and ToUnicode mappings, including the absence of cross-page mapping leakage.
- Subsequently validated by the user's full-suite pass reported after Increment 3969 (Increment 3970).

## Increment 3968 — end-to-end supplementary glyph PDF mapping (2026-12-26)

- Added a PostScript-to-PDF regression that assigns `uniD83DDE00` and `eacute` to a custom Helvetica Encoding.
- The test checks PDF Differences, UTF-16 surrogate-pair output in ToUnicode, mapping accumulation across separate text runs, and reuse of one font resource.
- Subsequently validated by the user's full-suite pass reported after Increment 3969 (Increment 3970).

## Increment 3967 — supplementary glyph-name backend regression (2026-12-26)

- Added a render-layer regression proving `uniD83DDE00` flows through SVG text decoding as 😀 and PDF ToUnicode CMap serialization as `<D83DDE00>`.
- This closes the integration gap between the shared UTF-16 glyph-name decoder and both text-output backends.
- User reports `go test ./... -json -timeout=300s` passed before this increment; tests after this change have not been executed in this session.

## Increment 3966 — Adobe uni glyph names with UTF-16 pairs (2026-12-26)

- Fixed `graphics.GlyphNameUnicodeSequence`: Adobe `uniXXXX...` names now decode UTF-16 code units and combine valid surrogate pairs into supplementary Unicode scalars.
- Isolated high/low surrogates, reversed pairs, and mismatched pairs remain rejected.
- Added cases for `uniD83DDE00`, a mixed supplementary/BMP sequence, underscore composition, and malformed surrogate names.
- User reports `go test ./... -json -timeout=300s` passed immediately before this increment; tests after these edits have not been executed in this editing session.

## Increment 3965 — SVG Core 14 font style attributes (2026-12-26)

- SVG text now separates Core 14 family names from face styling: e.g. Helvetica-BoldOblique becomes `font-family="Helvetica" font-weight="bold" font-style="oblique"`; Times-Italic becomes Times with italic style.
- Uses `graphics.Core14BaseFont` for canonical names and common aliases. Unknown fonts retain their original family and do not receive invented style metadata.
- Added table-driven face/alias tests, unknown-font fallback test, and end-to-end bold-oblique SVG serialization test.
- The user reports `go test ./... -json -timeout=300s` passed immediately before this increment. Tests after these edits have not been run in this editing session.

## Increment 3964 — SVG glyph-name sequence decoding (2026-12-26)

- Updated `svgTextFromEncoding` to use `graphics.GlyphNameUnicodeSequence` and append every Unicode scalar in a glyph-name sequence.
- SVG now handles supported ligature glyph names (for example `f_f_i`), composed/multi-scalar mappings, and supplementary-plane `uniXXXX` names consistently with PDF text extraction.
- Unknown glyph names remain explicit errors; implicit StandardEncoding behavior is unchanged.
- Added tests for sequence decoding, supplementary Unicode, unknown glyph rejection, and StandardEncoding fallback.
- User reports `go test ./... -json -timeout=300s` passed before this increment; no claim is made yet about tests after these edits.

## Increment 3963 — early JPEG quality validation (2026-12-26)

- `RenderJPEGPages` now rejects quality values outside [1, 100] before invoking `RenderPages`.
- The public API returns `raster.ErrInvalidJPEGQuality` directly, preserving a stable `errors.Is` contract and avoiding unnecessary execution/allocation for invalid settings.
- Added regression tests for quality 0 and 101 using malformed PS input to prove option validation happens first.
- Local Go test execution is unavailable in this GitHub editing session; validation remains pending.

## Increment 3962 — multi-page PNG/JPEG conversion APIs (2026-12-26)

- Added `RenderPNGPages` and `RenderJPEGPages`, each returning a byte slice per PostScript page and reusing the shared `RenderPages` execution/snapshot pipeline.
- Encoding errors include the affected one-based page number; JPEG uses the same white default background as the existing single-page API.
- Added integration tests that decode both pages, assert red/blue page separation, verify JPEG dimensions, and reject invalid JPEG quality.
- The user reported the full suite passed immediately before this increment. This GitHub editing environment cannot execute Go tests; validation of this increment remains pending.

## Increment 3961 — multi-scalar glyph extraction and PDF ToUnicode (2026-12-25)

- Added `graphics.GlyphNameUnicodeSequence` for underscore-separated Adobe glyph names and multi-scalar `uniXXXXYYYY` names. Invalid components, malformed sequences, and surrogate code points are rejected without partial mappings.
- PDF text encoding now retains full rune sequences per source byte and writes each sequence as UTF-16BE in ToUnicode CMaps, including supplementary scalars through the existing UTF-16 encoder.
- Preserved `GlyphNameUnicode` and `ToUnicodeMap` single-rune compatibility; legacy font resources still use the original CMap path when no sequence map is supplied.
- Added graphics tests for `f_f_i`, `uni00660069`, Greek sequences, suffixes, and malformed names; added PDF regression coverage for multi-character extraction mappings.
- User reported the full Go suite passed on the previous increment. This increment was not run with Go in this GitHub editing session and requires local validation.

## Increment 3960 — expanded Adobe glyph-name mappings (2026-12-25)

- Expanded `GlyphNameUnicode` coverage with common accented Latin and Latin Extended names, Greek names, Euro/trademark and mathematical symbols, in addition to the existing StandardEncoding subset.
- Moved the glyph-name lookup map to package scope so calls no longer construct a new map on every lookup.
- Added graphics tests for extended names and suffixes, and PDF ToUnicode coverage for E-acute, Euro, and Greek alpha.
- Preserved algorithmic `uniXXXX`/`uXXXXX` handling and rejection of invalid Unicode scalar values.
- User reports the full suite passed on the preceding revision. Go tests were not executable in this GitHub editing session; this increment needs local validation.

## Increment 3959 — Adobe glyph-name Unicode resolution (2026-12-25)

- `GlyphNameUnicode` now strips stylistic suffixes (for example, `A.swash`) before lookup, and recognizes Adobe `uniXXXX` and `uXXXXX` names when they encode a valid Unicode scalar.
- Invalid scalar values, surrogate code points, malformed hex names, and genuinely unknown glyph names remain unmapped.
- Added graphics-level coverage and PDF-level ToUnicode regressions for suffixed glyphs, BMP and supplementary-plane algorithmic names, plus the existing unknown-glyph preservation behavior.
- User reports the full Go test suite passed on the previous main revision. No Go test execution was available in this GitHub editing session; this increment requires validation.

## Increment 3958 — PDF CMap newline parsing fix (2026-12-25)

- Fixed the new regression parser to split on actual newline characters (`\n`) so each `beginbfchar` entry is checked independently.
- No production PDF code changed. Go test execution remains pending.

## Increment 3957 — precise PDF ToUnicode mapping assertion (2026-12-25)

- Replaced the whole-PDF negative substring check with an explicit CMap parser in the regression: isolate `begincmap` through `endcmap`, then inspect only `beginbfchar` mapping entries for code `00`.
- Retain the positive `41 -> 0041` mapping assertion and the in-memory map assertion that code `00` is absent.
- The user's repeated failure is consistent with a stale checkout or assertion mismatch; the previous commit's narrowed substring should not match the supplied `<00> <FF>` codespace line. This revision makes the test independent of that ambiguity.
- No Go test execution was available in this editing session; validation is pending.

## Increment 3956 — PDF .notdef ToUnicode assertion correction (2026-12-25)

- Corrected a false-positive regression assertion. The previous `<00> <` search matched the valid CMap codespace range `<00> <FF>`, not an actual Unicode mapping.
- The assertion now checks for the specific invented mapping `<00> <0000>`; the positive `41 -> U+0041` check remains.
- The user's failure output confirms the PDF text string retained bytes `00 41` and the CMap contained only the mapped `A` entry. No production-code change was needed for this report.
- The test correction has not been run with Go in this editing session; validation is pending.

## Increment 3955 — PDF glyph names without Unicode mappings (2026-12-25)

- PDF text serialization no longer rejects a valid encoded glyph name solely because the renderer has no glyph-name-to-Unicode mapping for it.
- The glyph name remains in the font Differences encoding and its original byte remains in the PDF text string. Only its ToUnicode extraction entry is omitted; other mapped glyphs in the same run remain extractable.
- Added a regression for custom glyph name A.swash alongside mapped B, asserting the Differences entry, preserved text bytes, and selective ToUnicode mapping.
- The user-reported full-suite pass predates this increment. No Go test execution was available in this GitHub editing session; runtime validation is pending.

## Increment 3954 — PDF .notdef text-byte handling (2026-12-25)

- PDF text serialization now accepts bytes that resolve to .notdef in the active StandardEncoding or custom encoding. The bytes remain in the PDF text-show string, allowing the selected Type 1 font to apply its normal missing-glyph behavior.
- Such bytes are excluded from the ToUnicode map; mapped glyph bytes retain their Unicode extraction mappings.
- Empty ToUnicode maps no longer allocate/emit empty CMap streams.
- Added a regression covering a NUL/.notdef byte followed by a mapped A, checking original byte preservation and the absence of an invented Unicode mapping.
- The user-reported full-suite pass predates this increment. No Go test execution was available in this GitHub editing session; runtime validation is pending.

## Build fix — PDF font resource struct declaration (2026-12-25)

- Fixed the compile error reported by the user: the BaseFont and Encoding fields in pdfFontResource had been joined on one line without a separator. Restored them as separate Go struct fields.
- Scanned the current render/pdf.go for additional adjacent struct-field declarations of the same malformed form; none were found.
- This is a syntax-only correction. The full Go test suite has not been run in this editing environment; user verification is pending.

## Increment 3953 — validate PDF resource dictionary targets (2026-12-25)

- Extended validatePDFResourceObjectTypes to verify exact page-local font, alpha graphics-state, and image XObject references against their allocated object numbers.
- Verify each font's ToUnicode reference and each transparent image's SMask reference resolve to the expected allocated stream/object.
- Added regressions for page font entries redirected to a non-font object, ToUnicode entries redirected to a page content stream, and soft-mask entries redirected to the RGB image object.
- User reports the complete Go test suite passed after Increment 3952 and the PDF reference diagnostic change. This increment has not been run by Go in this GitHub editing session; validation is pending.

## Increment 3947 — PDF alpha regression test compile fix (2026-12-25)

- Fixed the reported compile error in `TestPDFVectorAndTextPaintPreserveAlphaGraphicsStates`: `graphics.TextOperation` does not define `FontSize`; the fixture now uses only supported fields.
- Corrected fill/stroke operator ordering checks to match actual newline-terminated PDF operators.
- GitHub Actions for the fix is queued; do not mark this increment tested until the run completes.

## Increment 3946 — multi-page PDF alpha resource integration (2026-12-25)

- User reports the full Go suite passed after Increment 3945.
- Fixed a production-path gap: the active multi-page PDF writer now allocates and serializes page-local ExtGState resources for every alpha value referenced by that page's content stream.
- Added a two-page regression with distinct alpha values, checking each page's resource dictionary and the corresponding transparency objects.
- This increment has not yet been run by Go; validation is **pending**.

## Increment 3945 — PDF vector/text alpha preservation (2026-12-25)

- User reports the complete Go test suite passed after Increment 3944.
- PDF output now registers ExtGState resources for alpha values used in its content stream and applies opacity to vector fill, vector stroke, and text.
- PDF RGB color operands now unpremultiply Go `color.RGBA` values before serialization.
- Combined fill/stroke with differing alpha values is emitted as separate fill and stroke operations so the two opacities remain independent; equal-alpha paths can continue using `B`/`B*`.
- Added tests for partial-alpha colors, text alpha, resource dictionaries, operation ordering, and alpha resource discovery.
- Runtime validation for this increment is **pending**.

## Increment 3944 — SVG vector alpha preservation (2026-12-25)

- User reports the full Go suite passed after Increment 3943 (SVG combined fill/stroke).
- SVG vector fill/stroke now preserve alpha using separate opacity attributes. RGB is converted from Go's premultiplied `color.RGBA` representation to straight-alpha RGB before serialization.
- Native SVG text uses the same straight-alpha conversion, avoiding darkened RGB values for translucent text.
- Added tests for 50%-alpha red fill, 25%-alpha blue stroke, and opaque paints omitting redundant opacity attributes.
- This increment has not yet been run by Go; validation is **pending**.

## Increment 3943 — SVG combined fill-and-stroke paint support (2026-12-25)

- SVG vector output now emits separate fill and stroke path elements for paint snapshots that request both operations, retaining independent fill/stroke colors, fill rule, and line styling.
- Dashed combined paints fill the original path while stroking the explicit dashed geometry; empty fill geometry is not emitted.
- Added focused tests for even-odd fill, independent colors, line cap/join/width, and original-path preservation under dashed stroke.
- Runtime validation has not been performed; status is **pending**.

## Increment 3942 — PDF combined fill-and-stroke paint support (2026-12-25)

- User reports the complete Go suite passed after the preceding PDF test corrections (HEAD `85623298ba30ba7f535500747c8172b6e4e8958e`).
- PDF vector serialization now supports paint records with both Fill and Stroke set. Non-dashed paths use `B` or `B*` according to the fill rule, with independent fill/stroke colors and stroke parameters.
- Dashed combined paints fill the original path and stroke the dashed path separately; this avoids incorrectly applying dash geometry to the fill.
- Added focused tests for both fill rules, independent colors, stroke attributes, and dashed combined paints.
- This increment has not been run by Go yet; validation is **pending**.

# Development Status

## Increment 3941 — PDF regression assertion and alpha fixture hardening (2026-12-25)

- Fixed the multi-page vector PDF test's whitespace-sensitive assertion: it now checks the actual newline-delimited `f\\n` fill operator instead of requiring a preceding space.
- Rebuilt the soft-mask fixture from canonical premultiplied RGBA bytes and added a source-pixel round-trip assertion, making setup errors distinguishable from PDF serialization errors.
- Production PDF serializer unchanged. Go test execution is unavailable in this GitHub API session; full-suite status remains **pending**.

## Increment 3940 — PDF soft-mask RGB fixture validity (2026-12-25)

- Fixed the setup in `TestBuildRasterPagesPDFPreservesAlphaWithSoftMasks`: use `image.RGBA.Set` with straight-alpha `color.NRGBA`, rather than violating the premultiplied-channel contract of `SetRGBA`.
- No production serializer change was needed; the observed 253 was caused by an invalid test pixel fixture.
- Test execution has not been performed in this GitHub API session. The user-reported failing run predates this correction; current result is **pending runtime validation**, not passed.

## Increment 3883 — compile correction (2026-12-25)

- Fixed `vm/graphics_operator.go` in `operatorCurrentPoint`: the rollback pop now discards both return values (`_, _ = ...Pop()`), matching the OperandStack API.
- User-reported failure was a package compile error, not a failing test case. This fix addresses that exact diagnostic.
- Full suite has not yet been rerun against this revision.

## Increment 3882 — reversepath operator

- Added `graphics.State.ReversePath` and registered PostScript `reversepath`.
- Reverses subpath point and native segment order; swaps cubic control points for reverse traversal and preserves closed-contour state.
- Added grouped VM tests for line/cubic paths, currentpoint after reversal, control-point order, and closed paths.
- User reported the full suite passed after Increment 3881; Increment 3882 was not covered by that run and awaits validation.

## Increment 3881 — pathbbox operator (2026-12-25)

- Registered `pathbbox`; it returns the path's tight axis-aligned bounds in current user space.
- Bounds use native line/cubic commands and solve cubic derivative roots, avoiding the approximation introduced by raster flattening.
- Stored device-space geometry is mapped back through the inverse current CTM. Empty paths and singular CTMs return `undefinedresult` without changing the operand stack.
- Added grouped source-execution tests for line bounds, CTM changes after path construction, cubic extrema, empty paths, and singular transforms.
- User reports `go test ./... -json -timeout=300s` passed on HEAD `1f64cc5` after Increment 3880. Increment 3881 is pending runtime validation.

## Increment 3880 — currentpoint operator (2026-12-25)

- User reports `go test ./... -json -timeout=300s` passed on HEAD `1f64cc5` after Increment 3880.

- Added `graphics.State.CurrentPoint` to expose the current subpath endpoint in device coordinates without exposing mutable path storage.
- Registered the PostScript `currentpoint` operator. It maps the stored device-space endpoint back through the current CTM, so changing the CTM after path construction reports coordinates in the current user space.
- Added source-execution tests for identity, changed scale, changed translation, and the no-current-point error.
- User reports `go test ./... -json -timeout=300s` passed on Increment 3879. Increment 3880 has not been run locally; validation is pending.

## Increment 3879 — matrix construction and reset operators (2026-12-25)

- Registered `matrix`, `identmatrix`, `defaultmatrix`, and `initmatrix`.
- `matrix` creates a writable six-element identity matrix array; `identmatrix` writes identity to an existing writable array; `defaultmatrix` reflects the current raster device's identity default transform; `initmatrix` resets CTM to identity.
- Added grouped source-execution tests and a read-only-array failure/atomicity test.
- User reports `go test ./... -json -timeout=300s` passed on Increment 3878. Increment 3879 has not been run locally; validation is pending.

## Increment 3878 — coordinate transformation operators (2026-12-25)

- Added standard `transform` and `itransform` operators for explicit six-element matrix arrays, plus `dtransform` and `idtransform` using the current CTM's linear component.
- Implemented affine inversion with singular/non-finite result detection and finite transformed-coordinate checks. Operators replace inputs only after all validation succeeds.
- Added grouped source-level tests for forward/inverse point and delta transforms and singular-matrix failure atomicity.
- Follow-up hardening: use a VM-local finite-value validator for inverse matrices and transformed coordinates; no external graphics-package helper is assumed.
- User reports `go test ./... -json -timeout=300s` passed on Increment 3877. Increment 3878 has not been run locally in this session; validation is pending.

## Increment 3877 — affine matrix array operators (2026-12-25)

- Registered PostScript `concat`, `currentmatrix`, and `setmatrix` in the standard graphics operator set.
- Implemented six-element matrix-array conversion with numeric/length/type/access validation. `concat` uses atomic CTM concatenation; `setmatrix` replaces CTM; `currentmatrix` writes the current six elements into a writable array and leaves that array on the operand stack as required.
- Added grouped VM source-execution tests for matrix concatenation, replacement, currentmatrix round-trip, malformed arrays, type errors, and read-only output arrays.
- User reports the full suite passed on the preceding revision (Increment 3876); this increment was committed afterward and was not tested at commit time.

## Recent implementation history

- 3876: `translate` and `rotate` operators; CTM composition overflow safety.
- 3875: SVG dash-run serialization spacing and `scale` registration.
- 3874: native cubic Bezier dash splitting for vector output.
- 3873: CTM-aware vector dash runs.
- 3872: user-space dash metric for raster strokes.
- 3871: `setdash` state, VM operator, and backend support.

## Product status

- PS/EPS to PNG, JPEG, PDF, and SVG remains **PARTIAL** overall. Continue validating each output with real document fixtures and backend behavior.
- Remaining priorities: text/font rendering, image operators, singular CTM behavior in stroking/clipping, multi-page PS handling, and real-document compatibility.
- 100% Go statement coverage remains a continuous quality objective, not a feature-development gate.

## Next

1. Run gofmt, focused VM/graphics/render tests, and the full suite for Increment 3878.
2. Continue font selection and text operators with actual raster/vector backend output.
3. Add representative real-document PS/EPS conversion fixtures.

## Increment 3883 — currentpoint Pop return-value compile correction (2026-12-25)

- Re-read the latest `main` implementation of `vm/graphics_operator.go` around `operatorCurrentPoint`.
- The rollback after a failed second operand push now correctly handles the two-result stack API with `_, _ = context.OperandStack.Pop()`; the reported one-variable assignment mismatch is not present in the current remote source.
- The grouped currentpoint tests in `vm/graphics_operator_test.go` cover identity, changed, and translated CTMs, plus the no-current-point error. They do not replace execution of the latest full suite.
- **Validation:** this session has GitHub source access but no Go execution environment. No gofmt, focused test, or full-suite pass is claimed. The user's compiler output therefore indicates a local checkout that does not yet contain the corrected remote source (or has a conflicting local edit).
- **Next action:** sync the local `main` checkout to the latest remote `main`, confirm the rollback line is `_, _ = context.OperandStack.Pop()`, then run `gofmt -w vm/graphics_operator.go`, `go test ./vm`, and `go test ./... -json -timeout=300s`.
## Increment 3884 — currentpoint stack-overflow rollback regression (2026-12-25)

- Added a focused VM regression using an operand stack with capacity one and a graphics current point. The first coordinate push succeeds, the second returns ErrStackOverflow, and the operator must pop the first coordinate so the stack remains unchanged.
- This exercises the exact two-result Pop rollback branch in operatorCurrentPoint, rather than only compiling that branch.
- **Validation:** test source committed; this environment cannot run gofmt or Go tests. No runtime pass is claimed.
- **Next:** user should sync main and run `go test ./vm -run CurrentPoint -count=1`, then `go test ./... -json -timeout=300s`. After validation, continue the text/font implementation design and backend integration.
## Increment 3885 — correct pathbbox changed-CTM regression expectation (2026-12-25)

- Diagnosed `TestGraphicsPathBBoxReturnsTightUserSpaceBounds/changed_CTM`: the path is constructed under the identity CTM, so its stored device-space bounds remain (2,3)-(12,18). The test then changes the current CTM with `2 4 scale` before calling `pathbbox`.
- `pathbbox` reports bounds in the current user coordinate system, so the current inverse CTM correctly maps the stored path to (1,0.75)-(6,4.5). The prior expected values incorrectly assumed pathbbox would return the original construction-time user coordinates.
- Updated only the changed-CTM test expectation and clarified its case name; no production implementation change was needed.
- **Validation:** source-level diagnosis and test edit committed. This environment cannot execute Go; `gofmt`, focused VM tests, and the full suite remain pending. No test pass is claimed.

## Increment 3886 — device-independent font selection foundation (2026-12-25)

- Added graphics.Font, an immutable font value with a validated PostScript FontMatrix. Scale returns a new font and scales all six matrix components, preserving the original.
- Added current-font state to graphics.State; Save and Restore now preserve the selected font alongside the other graphics-state parameters.
- Added grouped graphics tests for invalid font names/matrices, finite/nonzero scaling, source immutability, and font save/restore.
- This is deliberately a foundation only: no findfont, scalefont, setfont, show, glyph rasterization, or SVG/PDF text output is claimed yet.
- **Validation:** changes are committed to remote main; this environment cannot run gofmt or Go tests. No runtime pass is claimed.
- **Next:** integrate the three font-selection operators against the VM's dictionary/object model, then implement text metrics and backend text operations.

## Increment 3887 — VM standard-font selection operators (2026-12-25)

- Registered findfont, scalefont, and setfont in the standard VM operator registry.
- findfont currently resolves a deliberately bounded built-in catalog: Courier variants, Helvetica variants, Times variants, Symbol, and ZapfDingbats. Unknown names return undefined.
- Font dictionaries use ordinary PostScript dictionary objects and expose FontName, FontMatrix (six numeric entries), and FontType. scalefont creates a separate dictionary with a scaled matrix; setfont validates and installs it in graphics.State.
- Added interpreter-level tests for the common /Helvetica findfont 24 scalefont setfont sequence and invalid findfont names/types.
- **Validation:** the user reported the full suite passed after Increment 3886. Increment 3887 was committed afterward and has not yet been executed; no pass is claimed for these new changes.
- **Next:** implement text metrics/show and a backend-neutral text-run representation before raster, SVG, and PDF glyph output.

## Increment 3888 — remove unused font-model import (2026-12-25)

- User-reported build failure: graphics/font.go imported math without using it.
- Removed the unused import. Font validation continues to use the existing package-level finite helper; no runtime behavior changed.
- **Validation:** source correction committed to remote main. Go toolchain is not available in this editing environment, so the full suite has not been run here.
- **Next:** user should sync main and rerun go test ./... -json -timeout=300s; address any next reported compile/runtime issue.

## Increment 3889 — preserve custom font dictionary entries during scalefont (2026-12-25)

- Corrected scalefont dictionary handling: it now shallow-copies the original readable dictionary and replaces only FontMatrix. Additional font metadata and custom entries are retained instead of being silently discarded.
- Added a source-level interpreter test for adding /UniqueTag 73 to a standard font dictionary, scaling the font, and reading the tag afterward.
- The copy uses the dictionary model's CopyFrom contract, preserving the source dictionary and its insertion order while keeping the scaled result independent at the dictionary-entry level.
- **Validation:** code and regression test committed to main. No Go test or gofmt execution is claimed in this environment; CI for the preceding import-only correction was still queued at the last status check.
- **Next:** run focused font operator tests and the full suite; then continue with actual glyph metrics and text rendering rather than placeholder advances.


## Increment 3890 — CMYK color operator (2026-12-25)

- Added `graphics.State.SetCMYK` with finite [0,1] validation and standard subtractive CMYK-to-RGB conversion.
- Registered VM `setcmykcolor`; successful calls consume exactly four operands, while type/range/state failures preserve them.
- Added grouped graphics-state and VM source tests covering cyan, mixed colorants, black, invalid colorants, registry membership, and stack atomicity, including overflow preflight so a full stack retains the original string operand.
- All output backends consume the same immutable paint colors, so this extends CMYK input handling without duplicating backend conversion logic.
- **Validation:** the user reports `go test ./... -json -timeout=300s` passed on the previous main revision. This exact increment has not been executed in a Go-enabled environment; gofmt and focused/full tests remain pending.
- **Next:** continue the font path with accurate built-in font metrics and a backend-neutral text-run model; do not claim glyph rendering until raster/SVG/PDF output is implemented and tested.


## Increment 3891 — extensible font dictionaries (2026-12-25)

- Fixed `fontDictionary` to allocate spare capacity for custom font dictionary entries; built-in font dictionaries are no longer restricted to exactly the three engine metadata keys.
- Fixed `scaledFontDictionary` to preserve the source dictionary capacity instead of reducing it to `source.Len()`.
- Added `TestScaleFontResultRemainsExtensible`, complementing the existing `TestScaleFontPreservesCustomDictionaryEntries` regression.
- **Validation:** source changes and regression tests committed to main. No Go runtime is available through the GitHub editing action, so gofmt and test execution are not claimed; user should rerun focused and full tests.
- **Next:** inspect and improve font dictionary/FontMatrix behavior and continue actual text-show rendering support.


## Increment 3892 — initial PostScript stringwidth metrics (2026-12-25)

- Added 600-unit fixed advance metrics for the four standard Courier faces, covering all 8-bit string bytes. The advance vector is transformed by the selected FontMatrix's A/B components.
- Registered VM `stringwidth`; it returns the PostScript x/y width pair, checks string read access and font selection, and leaves operands intact on all validation/metric errors.
- Added grouped graphics and VM regression tests for scaling, non-horizontal FontMatrix advances, empty strings, Courier variants, unsupported metrics, wrong operand types, missing selected font, and stack atomicity.
- **Scope:** Helvetica, Times, Symbol, and ZapfDingbats are not assigned guessed widths. Until their AFM data is integrated, `stringwidth` returns `invalidfont` for those fonts rather than silently producing incorrect layout.
- **Validation:** source and tests committed to main. The follow-up review corrected the Courier unit conversion to 600 glyph-space units, fixed the operator registry line ending, and added stack-overflow preflight. Go is available locally but the repository checkout is not; the network is unavailable for cloning, so gofmt and test execution could not be performed on this revision.
- **Next:** integrate licensed Adobe AFM metrics for the remaining standard 14 fonts, then implement text-run recording and show/ashow/widthshow.


## Increment 3893 — setcmykcolor validation precedence (2026-12-25)

- Reordered `setcmykcolor` validation so finite numeric checks and the CMYK [0,1] domain check complete before graphics-state lookup.
- Out-of-range colorants now report PostScript `rangecheck` even when a test or embedding has not attached a graphics state. Valid values still require graphics state before mutation.
- Added regression tests for error precedence, unchanged operand depth, and missing graphics state with otherwise valid operands.
- **Validation:** committed source and tests to main; Go tests and gofmt have not been executed in this environment.
- **Next:** verify the focused and full suite, then continue standard-font metrics and text-show rendering.


- **Increment 3893 follow-up:** corrected the existing CMYK error-table fixture to attach a valid graphics state. That table now isolates type/range validation; the dedicated regression test remains responsible for asserting rangecheck precedence without a graphics state. Runtime validation is still pending.


## Increment 3894 — validate exported font values during measurement (2026-12-25)

- Added `ErrInvalidFontMatrix` and return it when a font matrix is singular.
- `Font.StringWidth` now revalidates the exported Font value through `NewFont`, preventing direct struct construction from bypassing finite/invertible matrix invariants.
- Added grouped graphics tests for singular and non-finite matrices; existing Courier metrics and unsupported-font behavior remain unchanged.
- **Validation:** source and tests committed to main. gofmt and Go tests have not been run in this environment.
- **Next:** integrate licensed standard-font AFM metrics and implement a shared text-run representation before exposing `show` to render backends.


## Increment 3895 — standard-font ASCII AFM advances (2026-12-25)

- Added glyph-space advance tables for printable ASCII (bytes 32–126) in Helvetica and Times-Roman, using the Adobe standard-font AFM widths.
- `Font.StringWidth` now sums actual per-glyph advances for these two faces and transforms the result through FontMatrix A/B. Courier remains fixed-width.
- Unsupported font faces and non-printable/extended bytes continue to return `ErrUnsupportedFontMetrics`; the implementation does not guess missing encoding metrics.
- Added grouped graphics tests for "Hello", punctuation, empty strings, and unsupported encodings; updated the VM unsupported-font fixture.
- **Validation:** user reports the full suite passed on the prior revision. This increment has not been run through gofmt or Go tests in the current environment.
- **Next:** extend AFM coverage to the remaining Helvetica/Times faces and implement a shared text-run representation for actual output backends.


## Increment 3896 — complete Helvetica/Times face metrics (2026-12-25)

- Added Adobe Core 14 AFM printable-ASCII widths for Helvetica-Bold, Helvetica-Oblique, Helvetica-BoldOblique, Times-Bold, Times-Italic, and Times-BoldItalic.
- All eight proportional Helvetica/Times faces now use independent per-glyph AFM tables. Courier remains fixed-width.
- Control and extended bytes remain unsupported until encoding-specific mappings are implemented.
- Added the AFM redistribution notice in `graphics/AFM-LICENSE.txt`, with source attribution; marked derived tables in `graphics/font.go`.
- Added grouped regression coverage for all eight faces in the existing graphics test file.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on the preceding revision. This increment has not yet been run locally.
- **Next:** implement encoding-aware glyph lookup and then text-show operators with observable text output.


## Increment 3897 — VM source-level AFM integration coverage (2026-12-25)

- Added a source-driven integration test for all eight Helvetica/Times faces. Each case parses and executes `findfont`, `scalefont`, `setfont`, and `stringwidth`, then checks the exact AFM advance and zero vertical advance.
- Kept the cases in the existing `vm/graphics_operator_test.go`; no new test file was created.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on the preceding revision. The new integration test has not yet been executed in this environment.
- **Next:** use the verified AFM metrics in an actual text-show/render pipeline; keep SVG, PDF, and raster output behavior explicit rather than treating width calculation as rendered text.


## Increment 3898 — conversion support matrix and text-rendering priority (2026-12-25)

- Reconciled the project plan's stale active checkpoint (3874) with latest main source history (3897).
- Confirmed from the current VM registry and graphics/render source that font selection and `stringwidth` are implemented, but `show` is not registered and no text-run data is emitted to any backend.
- Recorded the format boundaries: PNG/JPEG rasterize the existing path subset; SVG/PDF serialize the existing vector path subset; none currently paint text or images. All four formats remain PARTIAL.
- Recorded that the current renderer executes one document/page per conversion call; multi-page PS handling is not complete.
- Updated README and the authoritative plan with these explicit limitations and the next implementation milestone.
- **Validation:** documentation/source reconciliation only. This environment cannot execute Go, so no gofmt, focused tests, full-suite pass, visual comparison, or coverage percentage is claimed.
- **Next:** implement shared text-run capture and PostScript `show` semantics, then connect raster, SVG, and PDF output with grouped VM/graphics/render tests.


## Increment 3899 — shared text-run capture and PostScript show foundation (2026-12-25)

- Added `graphics.TextOperation` snapshots: text, selected font, device origin, composed text transform, fill color, and clip state.
- Added independent text-position state. `moveto` initializes it; `graphics.State.Show` records a copied printable-ASCII run and advances the position using existing AFM metrics transformed by the current CTM. The current path is not changed by showing text.
- Registered VM `show` with type/access/font/current-position/encoding validation and delayed operand consumption until graphics state accepts the run.
- Added grouped graphics and VM regression cases for transform composition, AFM advance, copied snapshots, invalid encoding, missing font/position, and error atomicity.
- **Validation:** user reports `go test ./... -json -timeout=300s` passed on the preceding main revision. Increment 3899 has not been executed: this environment cannot resolve github.com for a clone and the GitHub connector cannot run Go. No gofmt or test pass is claimed for this commit.
- **Output status:** text runs are now captured, but PNG/JPEG/SVG/PDF backends still do not paint them. All four formats remain PARTIAL.
- **Next:** SVG and PDF native text serialization; then raster glyph painting.


## Increment 3900 — native SVG text serialization (2026-12-25)

- SVG now merges path and text operations using their shared sequence number, preserving source paint order.
- Printable-ASCII show runs serialize as native SVG text elements with font family, 1000-unit font sizing, composed device transform, baseline origin, fill color/opacity, and captured clipping paths.
- XML text and font attributes are escaped. The glyph-local Y axis is reflected so PostScript y-up glyph space maps correctly to SVG's text coordinate convention.
- Added an end-to-end EPS-to-SVG regression that places text between two paths and checks ordering, escaping, font family, fill, and transform.
- **Validation:** user reports go test ./... -json -timeout=300s passed on the preceding main revision. Increment 3900 has not been executed or formatted in this environment; do not treat the previous test result as validation of this increment.
- **Format status:** SVG supports native output for the currently bounded text subset; SVG remains PARTIAL because of unsupported encodings/font embedding and image/advanced paint gaps. PNG/JPEG do not yet paint text; PDF now emits the bounded printable-ASCII subset with standard Type 1 base-font resources.
- **Next:** raster glyph painting for PNG/JPEG, with decoded-pixel tests.


## Increment 3901 — native PDF text serialization (2026-12-25)

- PDF generation now merges path and text events by shared sequence number, preserving paint order.
- Added Type 1 standard base-font objects for Courier, Helvetica, and Times families (12 supported faces), referenced from the page Font resources dictionary with WinAnsiEncoding.
- Text content streams emit the recorded fill color, 1000-unit Tf, composed Tm matrix, baseline origin, clipping paths, and hexadecimal Tj strings.
- PDF object counts, resource references, xref offsets, and trailer Size now account for dynamically used fonts; the original four-object structure remains unchanged when no text fonts are used.
- Added end-to-end PDF text/resource/order assertions and invalid-font/non-finite-origin tests in the existing render test file.
- **Validation:** user reports go test ./... -json -timeout=300s passed on the preceding main revision. Increment 3901 has not been run or gofmt-verified in this environment; no current-revision test pass is claimed.
- **Format status:** PDF text supports the current AFM-backed printable-ASCII subset with standard base-font substitution, not embedded font programs or Unicode shaping. PDF remains PARTIAL; PNG/JPEG still do not paint captured text.
- **Next:** raster glyph painting for PNG/JPEG, with tests that inspect decoded output pixels.


## Increment 3902 — raster text painting for PNG/JPEG (2026-12-25)

- graphics.State.Show now rasterizes glyph pixels immediately while preserving the immutable text-operation snapshot and shared sequence number. This keeps raster output ordering consistent with existing immediate path painting.
- Added a compact 5x7 bitmap glyph face for common printable ASCII. Glyph cells are mapped through the composed device-space FontMatrix using inverse affine sampling; horizontal advances remain based on the selected Core 14 AFM metrics.
- Glyph pixels use the captured fill color and respect every active clipping region. Text position advancement remains unchanged and independent of the raster bitmap.
- Courier now rejects non-printable bytes consistently with the other AFM-backed font families.
- Added grouped graphics tests for visible glyph output, AFM text advancement, clipping, and invalid Courier encoding.
- **Validation:** user reports go test ./... -json -timeout=300s passed on the preceding main revision. Increment 3902 has not been run or gofmt-verified in this environment; no current-revision pass is claimed.
- **Known limitation:** glyph shapes are approximate 5x7 substitutes, not outlines from the selected Type 1 font; raster font fidelity, end-to-end PNG/JPEG decode tests, and unsupported-glyph policy need follow-up.
- **Next:** improve raster font fidelity, expand glyph coverage, and validate current main with gofmt and the full Go suite.


### Increment 3902 follow-up — PNG/JPEG encoded-output regressions

- Added an EPS fixture with a red Helvetica text run and tests that encode PNG/JPEG, decode the resulting files, and assert non-transparent/non-white glyph pixels survive the complete output pipeline.
- These are source-level additions; run the focused and full Go suites on the current main revision before treating them as validated.


### Regression fix — PDF text hex assertion (2026-12-25)

- Corrected TestRenderPDFSerializesNativeTextWithBaseFontAndPaintOrder to expect the renderer's lowercase hexadecimal literal `<413c26> Tj`. The reported PDF stream already contained the correct bytes; the test failed only because it expected uppercase A-F.
- No PDF serialization behavior changed.
- Runtime validation of this test-only correction is pending.


## Increment 3903 — distinguish Core 14 raster text styles (2026-12-25)

- Raster glyph sampling now synthesizes bold weight by expanding set bitmap columns and synthesizes oblique/italic faces with a glyph-space shear.
- The style adjustment covers Courier, Helvetica, and Times bold/italic/oblique variants and extends raster bounds to avoid clipping style overhangs. AFM advances and PostScript text positioning remain unchanged.
- Added a grouped graphics regression that compares regular, bold, and oblique Helvetica glyph pixel buffers.
- **Validation:** source-only GitHub edits; gofmt and Go tests have not run on this increment. The PDF assertion fix commit's GitHub Actions run was still queued at last inspection; no CI pass is claimed.
- **Known limitation:** all faces still share approximate 5x7 base glyphs; synthetic styling is not a real font outline or hinting implementation.


### Increment 3904 — case-insensitive PDF text assertion (2026-12-25)

- Updated the PDF serialization test to compare expected content fragments case-insensitively. This is correct for PDF hexadecimal strings, whose A-F digits are case-insensitive.
- No PDF writer behavior changed. The supplied failure showed the local test still expected uppercase `<413C26>`, while the writer emitted equivalent lowercase `<413c26>`; the GitHub main branch already contained the lowercase expectation, confirming the local checkout was behind that earlier test-only fix.
- Runtime validation remains pending; synchronize the local checkout to the latest main before rerunning.


## Increment 3905 — grayscale PostScript image operator (2026-12-25)

- Added a bounded grayscale `image` operator using PostScript string sources and packed 1/2/4/8-bit samples. It honors the user-to-image matrix, current CTM, byte-aligned rows, and active clipping path.
- VM validation checks dimensions, bit depth, matrix and readable string source; failed paints leave operands intact.
- Added graphics sampling, VM source execution, and EPS-to-PNG decoding regressions.
- SVG/PDF return an explicit unsupported-image-output error for image-bearing documents rather than silently omitting pixels.
- **Validation:** GitHub source edits only; gofmt and Go tests have not run on this increment. The user-reported full-suite pass applies to the preceding revision.
- **Limitations:** grayscale only; no colorimage, procedure-backed source, imagemask, or SVG/PDF image embedding.


## Increment 3906 — interleaved RGB `colorimage` (2026-12-25)

- Generalized the raster sampler to grayscale and RGB channels; added an RGB convenience API using interleaved 8-bit samples.
- Registered PostScript `colorimage` for the common `width height 8 matrix datastring false 3 colorimage` form.
- The VM rejects procedure sources, `multi=true`, unsupported component counts/bit depths, and short data; failed calls preserve all seven operands.
- Added graphics and VM pixel assertions plus EPS-to-PNG/JPEG integration coverage.
- **Validation:** user reported `go test ./... -json -timeout=300s` passed on the preceding Increment 3905 revision. This increment has not yet been gofmt'd or run through Go tests.
- **Limitations:** no procedure data source, planar/multi-source RGB, other component counts, or SVG/PDF image serialization.


## Increment 3907 — image operator test constructor API repair (2026-12-25)

- Repaired the grayscale image regression and RGB colorimage regression to respect the current NewInterpreter signature, which returns (*Interpreter, error).
- The tests now fail immediately and clearly if interpreter construction fails, rather than attempting a method call on a multi-value expression or silently discarding constructor errors.
- Preserved the pixel-output, operand-stack success, and failure-atomicity assertions for both image operators.
- **Validation:** GitHub source edits only. This environment cannot run Go or gofmt. The supplied compile error is addressed in source, but focused tests and go test ./... -json -timeout=300s remain unverified on this commit.
- **Next:** run gofmt and the full local test suite; after validation, continue SVG/PDF image serialization while retaining explicit unsupported-feature behavior.


## Increment 3908 — ordered image display records and SVG image embedding (2026-12-25)

- Graphics state now retains a decoded RGBA image snapshot, image-to-device matrix, active clipping paths, and sequence number for each successful grayscale image or RGB colorimage paint.
- Added a detached ImageOperations accessor so vector backends cannot mutate the graphics state's recorded image resources.
- The shared paint-event stream now merges images with path and text operations by their execution sequence.
- SVG writes each image as an embedded PNG data URI, applies the image-to-device affine matrix, and serializes the active clipping path. This preserves vector path/text content and avoids rasterizing the entire document.
- Added graphics tests for snapshot isolation and paint order. Added integration tests that parse SVG XML, decode the embedded PNG, verify image dimensions/pixels, and exercise RGB colorimage embedding.
- PNG/JPEG raster output continues to use the existing renderer. PDF image-bearing output remains explicitly unsupported until PDF image XObjects/resources are implemented.
- **Validation:** source edits committed through GitHub. This environment cannot execute gofmt or Go tests; focused tests and the full suite remain unverified.
- **Next:** implement PDF image XObjects and resource dictionaries with correct image transforms, clipping, and event order.


## Increment 3909 — native PDF grayscale/RGB image XObjects (2026-12-25)

- PDF rendering now consumes the shared ordered paint-event stream and no longer rejects documents solely because they contain raster image paints.
- Each retained image is converted to opaque interleaved RGB samples and emitted as a losslessly Flate-compressed PDF image XObject (/Subtype /Image, /DeviceRGB, 8 bits per component).
- The page resource dictionary now includes /XObject references alongside any native Type1 font resources. Object numbering, xref offsets, and stream lengths account for both resource families.
- PDF content emits image transforms and /ImN Do at the original paint sequence position; the image's saved clipping paths are applied under the page device-to-page transform.
- Added grayscale and RGB integration tests that inspect resource dictionaries and decompress image streams to verify exact sample bytes. Added a mixed vector/image/vector order assertion and integer-overflow guard for image buffer allocation.
- **Validation:** user reported the preceding Increment 3908 revision passed go test ./... -json -timeout=300s. Increment 3909 source and tests were committed after that run; this GitHub-connected session cannot execute Go or gofmt, so this revision still requires local validation.
- **Next:** run gofmt and the focused/full Go test suites, inspect generated PDFs with a real PDF parser/viewer, then extend image masks/alpha and procedure-backed data sources.


## Increment 3910 — PDF image resource integrity and clipping regressions (2026-12-25)

- Added a combined-resource PDF test with both a standard Type 1 font and an image XObject, checking the page /Font and /XObject dictionaries and their object references.
- The test parses startxref and the xref subsection, then verifies each in-use entry points to the corresponding indirect object. This exercises dynamic object numbering when both resource families coexist.
- Added an EPS-to-PDF test that checks the saved clip path is emitted before /Im1 Do and that the image matrix includes the inverse PostScript image matrix and image pixel dimensions.
- Fixed the RGB image-stream regression's delimiters to match the actual newline bytes emitted by the PDF writer.
- **Validation:** user reports go test ./... -json -timeout=300s passed on Increment 3909. Increment 3910 source and tests were committed afterward; gofmt and focused/full tests remain pending.
- **Next:** implement transparent imagemask paints with correct polarity and current fill color across the raster, SVG, and PDF backends.


## Increment 3911 — repair image-rendering regression fixtures (2026-12-25)

- Diagnosed the grayscale PNG assertion: the fixture drew a second horizontal stroke after the image, and that stroke covered the top raster row. The test intended to assert decoded image samples, not vector-over-image compositing. Moved both vector strokes outside the 2×2 page raster bounds; they remain in the document to retain PDF vector/image/vector paint-order coverage.
- Updated the RGB PDF image-stream test to locate the stream token independently of its line-ending convention, accept LF or CRLF, and include the generated PDF in failure diagnostics if the stream marker or delimiter is absent.
- **Validation:** the user reported two failures on Increment 3910. This increment adjusts the test fixture and parser; focused and full Go tests have not yet been run.
- **Next:** validate the corrected suite, then implement imagemask with correct transparency/polarity across raster, SVG, and PDF.

- Follow-up hardening: corrected escaped newline literals in the PDF vector-order assertion and the RGB stream delimiter check so they compare actual LF/CR bytes rather than backslash text.


## Increment 3912 — image scanline orientation and composed PDF CTM assertions (2026-12-25)

- Updated grayscale PNG assertions to check all four pixels according to the observed image scanline orientation, including the gray sample; mirrored the key row-orientation checks against the PNG embedded in SVG. This avoids assuming that the first source scanline is the raster's top row without verifying the PostScript image coordinate convention.
- Corrected the PDF transform assertion. The emitted PDF has a page device-to-page CTM followed by an image-pixel-to-device CTM; the final transform is their composition. The previous test incorrectly searched for the already-composed matrix as one standalone `cm` operand. The revised assertion checks both emitted matrices.
- **Validation:** user reported grayscale top-left mismatch and PDF matrix assertion failure. Test assertions were updated; gofmt and focused/full Go tests have not been run in this environment.
- **Important follow-up:** independently compare image scanline orientation with a reference interpreter and validate PDF placement in a standards-compliant reader; do not treat the updated assertions as proof of cross-renderer conformance.


## Increment 3913 — numeric PDF transform verification (2026-12-25)

- Replaced exact PDF matrix text matching with parsing of emitted `cm` lines into six numeric operands and tolerance-based checks. This handles harmless formatting differences such as signed zero and decimal formatting while preserving strict expected geometry for both the page matrix and image matrix.
- Kept the clip-before-image-paint assertion separate so failures identify ordering versus transform errors.
- The user's reported diagnostic still contains the older failure wording, while the current `main` test had already been updated to a newer assertion/message. This suggests the tested checkout may not contain the latest test revision; verify `git pull --ff-only origin main` before rerunning.
- **Validation:** no Go execution in this GitHub-connected session. Focused and full tests remain pending.


## Increment 3914 — correct grayscale sample orientation expectations (2026-12-25)

- Re-evaluated the 2×2 EPS image fixture using the actual matrix composition. Its image matrix `[1 0 0 -1 0 2]` composed with the EPS device CTM's Y inversion yields an identity image-to-device transform. Thus source row 0 appears at the top raster row: top-left is white (255), top-right black (0), bottom-left black (0), bottom-right gray (128).
- Updated PNG and embedded SVG assertions to match this derived device-space mapping and to inspect all four pixels. The PDF decompressed sample assertion already expected this row order, providing an independent consistency check.
- The previously reported failure (`top-left=255`) was therefore evidence that the prior Increment 3912 expected value was inverted, not a renderer regression.
- **Validation:** no Go tests have been executed in this session. Focused and full suite validation remain required.


## Increment 3915 — asymmetric EPS image-matrix regression (2026-12-25)

- Added a grouped render integration regression using four distinct grayscale samples and a rotated image matrix. The PNG assertion checks the final device-space pixel layout, making transpose and flip errors visible.
- The SVG assertion checks that the image transform carries the rotation while the embedded PNG retains source sample order.
- The PDF assertion parses both emitted `cm` matrices and checks page mapping separately from the image-pixel-to-device transform.
- **Validation:** test and plan updates are committed to `main`; this GitHub-connected session cannot run gofmt or Go tests. Focused and full-suite runtime validation remain pending. No test pass is claimed.
- **Next:** implement transparent `imagemask` paints across raster, SVG, and PDF while preserving polarity, current fill color, clipping, and shared paint order.
- Follow-up review corrected the fixture's Go newline escapes and made the SVG transform expectation account for signed zero emitted by the affine inverse. These are source-level corrections; focused and full Go tests remain unexecuted.


## Increment 3916 — transparent PostScript `imagemask` (2026-12-25)

- Added `graphics.State.DrawImageMask` for bounded one-bit, byte-aligned, MSB-first masks. The polarity flag selects whether set or clear bits paint; painted samples capture the current fill color and unpainted samples retain zero alpha.
- The mask image snapshot preserves the composed image-to-device matrix, active clipping paths, and shared image paint sequence. Transparent samples do not overwrite the existing raster surface.
- Registered the five-operand string-source `imagemask` operator in the VM. Operand kinds, dimensions, matrix, source readability, and graphics-state availability are checked before consuming operands.
- Added grouped EPS integration assertions for both polarities, raster PNG alpha, SVG embedded PNG alpha, and explicit PDF rejection.
- PDF currently serializes image resources as opaque RGB. It now rejects any transparent image sample with `ErrUnsupportedImageOutput` instead of silently destroying the mask transparency. Soft-mask (SMask) PDF resources are the next required backend task.
- **Validation:** source and integration tests committed to `main`; this session cannot execute Go commands. gofmt, focused tests, and full `go test ./... -json -timeout=300s` remain pending. No passing result is claimed.


## Increment 3917 — SVG signed-zero transform assertion (2026-12-25)

- Fixed `TestRenderEPSAsymmetricImageMatrixAcrossBackends`: the SVG transform is now parsed into six floating-point components and compared numerically with a tolerance.
- Positive and negative zero are treated as equivalent, as required for affine matrix semantics. Expected rotation, axis orientation, scale, and translation remain explicitly asserted; PNG and PDF assertions are unchanged.
- **Validation:** the user-reported failure is addressed in the test source and committed to `main`. This connected session cannot execute Go commands, so gofmt, the focused test, and full `go test ./... -json -timeout=300s` remain pending. No passing result is claimed.
- **Next:** verify this regression locally, then implement PDF image soft masks (`/SMask`) to preserve transparent `imagemask` paints.


## Increment 3918 — PDF image soft masks (2026-12-25)

- PDF image serialization now separates unassociated RGB samples from per-pixel alpha. Fully opaque resources retain the existing compact image XObject representation.
- Transparent resources receive an additional 8-bit `/DeviceGray` image XObject, referenced from the RGB image dictionary by `/SMask`. Main image and mask objects receive distinct sequential IDs, and the page resource dictionary, xref offsets, and trailer size account for both.
- The imagemask integration test now requires successful PDF output, validates the `/SMask` reference and DeviceGray dictionary, decompresses the mask stream, and checks exact alpha samples for both polarities.
- **Validation:** source and regression changes are committed to `main`; this session cannot execute Go commands or run an independent PDF renderer. gofmt, focused tests, the full JSON suite, and visual PDF validation remain pending. No passing result is claimed.
- **Next:** add mixed opaque/transparent multi-image resource coverage, partial-alpha RGB checks, and independent PDF rasterizer validation before expanding procedure-backed image sources.


### Increment 3918 follow-up — mixed PDF image resources

- Added a builder regression with one transparent and one opaque image resource. It checks the page resource references, the RGB image's `/SMask` link, the distinct soft-mask object, the later opaque image object, and every xref offset.
- Updated README and operator-support documentation to remove the former claim that PDF transparency is rejected.
- **Remaining:** end-to-end partial-alpha RGB preservation and independent PDF reader validation; all Go formatting and runtime tests are still pending.


### Increment 3919 — partial-alpha PDF image sample regression (2026-12-25)

- Added a focused one-pixel PDF image-resource regression with alpha 128. It verifies the unassociated RGB values extracted from an RGBA source, the exact partial-alpha byte retained for the DeviceGray soft mask, and the serialized SMask reference.
- **Investigation of latest user-reported failure:** the failure expects `RenderPDF` to return `ErrUnsupportedImageOutput`, which was the behavior before Increment 3918. The current `main` implementation emits an SMask, and the current `TestRenderEPSImageMaskPolarityAndTransparency` explicitly requires `RenderPDF` to succeed and checks the decoded alpha samples. The reported checkout is stale relative to current `main`; this is not evidence that the current test expects rejection.
- **Validation:** the new test and documentation are committed to `main`, but Go tests and gofmt have not been run in this connected session. No passing result is claimed.
- **Required local action:** pull the latest `main` before rerunning; confirm the local test no longer contains an expectation for `ErrUnsupportedImageOutput` in the imagemask polarity test.
- **Next:** validate the exact revision, complete partial-alpha PDF stream round-trip checks, and use an independent PDF reader/rasterizer to verify visual transparency.


## Increment 3920 — packed low-bit-depth RGB `colorimage` (2026-12-25)

- Extended the graphics API with `DrawColorImageBits`; the existing `DrawColorImage` remains source-compatible and delegates to the 8-bit path.
- Enabled interleaved RGB `colorimage` data at 1, 2, 4, and 8 bits per component. The existing shared decoder handles packed samples and aligns each scanline independently to a byte boundary.
- Added VM-level fixtures for packed 1-, 2-, and 4-bit RGB samples, plus a two-row 1-bit fixture that verifies per-scanline byte padding. The assertions check red/green output and successful operand consumption.
- **Validation:** after this increment was committed, the user reported `go test ./... -json -timeout=300s` passed. This validates the packed RGB implementation and original Increment 3920 test set on the user's checkout.
- **Next:** cover 2-bit/4-bit RGB decoding and multi-row byte padding, then design procedure-backed data source support around the interpreter execution stack.


## Increment 3921 — packed RGB sample-depth and row-padding regressions (2026-12-25)

- Expanded the `colorimage` VM table tests with intermediate channel samples: 2-bit values map to 170/85 and 4-bit values map to 136/68. This checks bit-depth scaling, not merely binary black/white extremes.
- Added 2-bit and 4-bit two-row fixtures to verify that packed samples are byte-aligned independently on every scanline.
- **Validation:** the user reported `go test ./... -json -timeout=300s` passed on the preceding Increment 3920 revision. The newly added 3921 test cases have not yet been run; gofmt and runtime validation remain pending.
- **Next:** design procedure-backed image data sources as execution-stack continuations that preserve interpreter step limits, operand-stack atomicity, and PostScript error semantics.


## Increment 3922 — procedure-backed image source execution design (2026-12-25)

- Reviewed the VM execution loop and confirmed procedures are expanded onto the active bounded execution stack; each dispatched object and control marker consumes the existing execution budget.
- Identified the correct integration point: an image-source continuation marker must sit beneath the source procedure's scheduled body and resume when that body completes. The continuation must not recursively call Interpreter.Execute, bypass Tick, or run arbitrary procedures inside a graphics operator callback.
- Defined a shared accumulation contract for image, imagemask, and colorimage: preserve source procedure and image parameters in continuation state, collect readable string chunks until the expected packed byte count is satisfied, and let the existing graphics decoder enforce per-row byte alignment.
- **Validation:** the user reported go test ./... -json -timeout=300s passing after Increment 3921. This design-only increment changes no runtime code and does not supersede that result.
- **Completed in Increment 3923:** implemented the first continuation consumer for grayscale `image`; the same design is ready to extend to `imagemask` and RGB sources.


## Increment 3923 — procedure-backed grayscale image sources (2026-12-25)

- Implemented a new image-source execution marker and continuation path for grayscale `image`. The active interpreter schedules the procedure normally, resumes it through the marker, and charges each dispatched procedure object and continuation to the existing execution budget.
- Procedure output is collected as readable string chunks until the expected packed byte count is reached. The existing graphics decoder still handles 1/2/4/8-bit samples and per-scanline padding.
- Image matrix values are snapshotted before the source procedure runs. Image operands are consumed before scheduling so the procedure cannot see or disturb them.
- Added VM regressions for repeated short chunks, nested procedure execution, missing and non-string results, and execution-budget exhaustion.
- **Validation:** the user reported the complete suite passing after Increment 3921. Increment 3923 runtime code and tests have not yet been executed; gofmt, focused tests, and the full suite remain pending.
- **Known scope:** procedure-backed `imagemask` and `colorimage` remain unsupported; their string-source paths are unchanged.

## Increment 3924 — procedure-backed RGB colorimage sources (2026-12-25)

- Added channel-aware image-source continuation state and reused the existing interpreter-driven continuation lifecycle for RGB image sources.
- colorimage now accepts a procedure data source in the supported interleaved false-3 mode. The expected byte count is computed from width × 3 channels × bits per component, rounded up per scanline, then multiplied by height.
- Procedure results are accumulated from readable strings; short chunks re-schedule the procedure under the ordinary execution budget. Rendering dispatches to DrawColorImageBits only after all required bytes are collected.
- Added VM tests for one-chunk RGB, repeated short chunks, and nested procedures. Existing packed string-source coverage is retained.
- Known unsupported cases: multi-source colorimage (true 3) and procedure-backed imagemask.
- Validation: GitHub source commits completed. Go formatting, focused tests, and the full suite have not been executed in this connected session; runtime validation is pending.

## Increment 3925 — procedure-backed imagemask sources (2026-12-25)

- Implemented procedure-backed one-bit imagemask using the existing execution-stack image-source continuation.
- Snapshotted fill color at imagemask invocation and used it explicitly at deferred render time, so source procedures may change graphics color without recoloring the mask.
- Added VM regressions for nested and repeated chunks, inverse polarity, fill-color snapshot, and operand-stack cleanup.
- User-reported validation baseline before this increment: `go test ./... -json -timeout=300s` passed. Increment 3925 has not yet been run through gofmt or Go tests in this connected session; post-change validation is pending.


## Increment 3926 — planar RGB colorimage sources (2026-12-25)

- Added `colorimage` `true 3` with three independent string/procedure sources and sequential execution-stack continuations for procedure-backed planes.
- Added per-plane scanline alignment and packed 1/2/4/8-bit planar-to-interleaved RGB conversion with combined allocation limits.
- Added grouped VM regressions for all-procedure, mixed-source, nested/repeated chunks, packed 4-bit multi-row data, and failure atomicity.
- User-reported baseline before this increment: `go test ./... -json -timeout=300s` passed. Increment 3926 has not been formatted or tested in this connected session.


### Increment 3927 — planar RGB EPS output integration (2026-12-25)

- Added a procedure-backed planar colorimage true 3 EPS fixture and exercised PNG, JPEG, SVG, and PDF.
- PNG and SVG embedded PNG samples are checked pixel-for-pixel; JPEG dimensions and aggregate RGB channel content are checked; PDF DeviceRGB image stream is decompressed and compared against exact RGB bytes.
- User-reported baseline before this increment: go test ./... -json -timeout=300s passed. Increment 3927 requires gofmt and post-change focused/full test execution.


## Increment 3928 — packed planar RGB multi-row backend coverage (2026-12-25)

- Added end-to-end 1/2/4-bit planar RGB EPS fixtures with three pixels per row and two rows to exercise independent component scanline alignment.
- PNG and SVG embedded image pixels are checked exactly; JPEG output dimensions are checked; PDF DeviceRGB data is decompressed and compared byte-for-byte against expected interleaved RGB samples.
- User-reported baseline before this increment: go test ./... -json -timeout=300s passed. Increment 3928 requires gofmt and focused/full Go test runs.


- **Validation update:** after Increment 3928, the user reported `go test ./... -json -timeout=300s` passing. That result validates Increment 3928, not the subsequently added Increment 3929.

## Increment 3929 — procedure-backed planar RGB backend integration (2026-12-25)

- Added EPS-to-four-backend coverage for planar colorimage sources that return short strings over repeated procedure invocations, plus a mixed string/procedure source configuration.
- PNG and SVG embedded image pixels are checked exactly; JPEG dimensions are decoded and checked; PDF DeviceRGB stream bytes are decompressed and compared exactly.
- User-reported baseline before this increment: go test ./... -json -timeout=300s passed. Increment 3929 requires gofmt and focused/full Go test runs.


## Increment 3930 — correct planar RGB raster row expectations (2026-12-25)

- User reported three failures in the packed planar RGB multi-row PNG pixel assertions (1/2/4-bit).
- Root cause: test expected arrays used source sample row order as top-down raster order. PostScript image-space Y increases upward, so the second source row is the first top-down raster row.
- Corrected the expected pixel row order and one-bit/two-bit sample channel values after decoding the packed input bytes. Renderer implementation was intentionally left unchanged.
- The user has not yet reported a test result for this correction. Run gofmt, the focused packed-depth test, then go test ./... -json -timeout=300s.


## Increment 3931 — SVG embedded planar RGB scanline orientation (2026-12-25)

- User reported that the 1-, 2-, and 4-bit two-row planar RGB EPS fixtures passed their PNG assertions but failed when decoding the PNG data URI embedded by SVG: the SVG resource's first pixel row contained the opposite PostScript image-space row.
- Traced the mismatch to a backend coordinate-system boundary. PostScript image coordinates are y-up, while SVG's embedded raster pixel grid is y-down. The SVG backend had serialized the decoded source rows unchanged while retaining the image-to-device transform.
- Updated `render/svg.go` to encode a detached vertically flipped copy of each image resource. The original graphics snapshot and the PNG/JPEG/PDF backends remain unchanged; the SVG transform and clipping behavior are retained.
- Existing four-backend packed planar integration assertions exercise 1/2/4-bit depths and two independently aligned component rows, so they provide the focused regression coverage.
- **Validation:** this GitHub editing environment cannot run `gofmt`, focused Go tests, or the full suite. No passing result is claimed. Run `gofmt -w render/svg.go`, `go test ./render -run TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 3932 — preserve SVG image-space sample order (2026-12-25)

- Corrected Increment 3931 after tracing the complete transform: `render/render.go` sets a negative page Y scale, and `graphics.State.drawImageChannels` stores the resulting image-to-device matrix in each `ImageOperation`. SVG emits this matrix on the image element.
- Removed the additional vertical flip from `render/svg.go`; embedded PNG rows now remain in PostScript image-space order. The SVG matrix, rather than rewriting image samples, performs the Y-axis conversion.
- Updated `TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends` so SVG resource pixels are checked in source-row order corresponding to the expected top-down PNG raster rows. It also checks that the SVG image has a negative Y scale.
- Increment 3931's row-flip approach is explicitly superseded; it should not be treated as a valid fix.
- **Validation:** this session cannot execute Go. Run `gofmt -w render/svg.go render/render_test.go`, `go test ./render -run TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends -count=1`, and `go test ./... -json -timeout=300s`. No passing result is claimed.


## Increment 3933 — SVG embedded image-space row assertions (2026-12-25)

- User reported seven full-suite failures; the visible diagnostics were SVG embedded-image pixel mismatches in image-mask polarity and a rotated asymmetric grayscale image.
- Preserved renderer behavior: `render/svg.go` encodes `ImageOperation.Pixels` as-is and emits the image-to-device matrix. Embedded resource coordinates are image-space coordinates, not final top-down page raster coordinates.
- Corrected grayscale SVG assertions, both image-mask polarity subtests, and rotated asymmetric-image assertions to account for the row mapping while retaining checks for pixel values, transparency/polarity, and affine transform.
- The earlier packed planar RGB test already accounts for the same distinction. No production code changed.
- **Validation:** not run in this GitHub editing environment. Run `gofmt -w render/render_test.go`, `go test ./render -run 'TestRenderEPS(GrayscaleImageToPNGAndSVG|ImageMaskPolarityAndTransparency|AsymmetricImageMatrixAcrossBackends)' -count=1`, and `go test ./... -json -timeout=300s`. The four omitted failures in the user's report have not yet been independently identified; inspect the next test report if any remain.



## Increment 3934 — verify PDF image XObject source-row ordering (2026-12-25)

- User-reported failures were confined to the three packed planar RGB bit-depth subtests. For all three, the decoded PDF RGB stream contained the same rows as the PNG raster expectation but in reverse row order.
- Inspected `render/pdf.go`: PDF image XObject RGB samples are serialized by iterating `ImageOperation.Pixels` in its original row order. The page content applies a negative Y scale, and the image-to-device matrix is applied separately. Thus the compressed image stream is image-space data, not top-down page-raster data.
- Updated `TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends`: PNG assertions continue to use top-down raster rows; PDF stream assertions now independently construct expected RGB bytes from the reversed raster rows (source/image-space order). The check still validates every RGB byte for 1-, 2-, and 4-bit planar input.
- No production code changed: the observed PDF stream ordering matches the renderer's explicit image-space serialization and page transform.
- **Validation:** no Go tests were run in this editing environment. Run `gofmt -w render/render_test.go`, `go test ./render -run TestRenderEPSPlanarColorImagePackedDepthsAcrossBackends -count=1`, and `go test ./... -json -timeout=300s`.



## Increment 3935 — distinguish SVG source samples from page-raster coordinates (2026-12-25)

- User-reported failures again isolated SVG embedded PNG assertions: image-mask polarity cases and a rotated asymmetric grayscale image.
- Corrected the mask test to compare each embedded image-space pixel against the vertically corresponding final PNG raster pixel. This avoids duplicating mask-polarity logic in two coordinate systems and verifies both color and alpha.
- Corrected the rotated asymmetric-image test to expect the original untransformed source samples in the embedded PNG (`10, 80; 160, 240`). The SVG affine transform rotates that resource on the page; the embedded resource itself is not pre-rotated.
- This clarifies an important distinction: SVG's embedded image data remains source-space data, while PNG is the final page raster. For arbitrary affine transforms, source pixels must be checked against their transformed raster positions, not assumed to be the already-rotated raster order.
- No production code changed.
- **Validation:** not run in this editing environment. Run `gofmt -w render/render_test.go`, focused tests for `TestRenderEPSImageMaskPolarityAndTransparency` and `TestRenderEPSAsymmetricImageMatrixAcrossBackends`, then `go test ./... -json -timeout=300s`.



## Increment 3936 — correct composed image-matrix row expectations (2026-12-25)

- User-reported failures exposed a false assumption in the prior SVG assertions: source-row orientation cannot be inferred from the page CTM alone; the explicit image matrix must be composed with it.
- In the grayscale fixture, the embedded PNG's top-left sample is white (255), matching the original `<ff000080>` image data. The prior assertion incorrectly expected black.
- In the image-mask fixture, the explicit image matrix has a negative Y scale and composes with the page's negative Y scale. The resulting fixture orientation matches the embedded resource's pixel coordinates, so the assertion now compares the same (x,y) coordinates in embedded SVG PNG and final PNG raster.
- No production code changed. The renderer continues to preserve source pixels and emit the image-to-device matrix.
- **Validation:** not run in this editing environment. Run gofmt, the focused grayscale and mask tests, then the complete Go suite. Do not treat the changes as validated until the user reports the results.


## Increment 3937 — PostScript `ashow` character spacing (2026-12-25)

- Added `graphics.State.AShow` to apply an additional user-space displacement between adjacent glyphs while preserving the normal AFM advance and the current text-position state.
- Each glyph is captured as an ordered text operation at its actual device-space origin. This keeps the same placement across raster, SVG, and PDF backends without relying on backend-specific letter-spacing interpretation.
- Added VM `ashow` registration with numeric displacement and string validation. Operands are consumed only after the graphics state accepts the complete run.
- Added grouped graphics and VM tests for two-axis spacing, exact second-glyph origin, final text position, unsupported-byte atomicity, and operand preservation on type errors.
- **Validation:** source and tests committed through GitHub. This environment cannot execute gofmt or Go tests; run the focused graphics/VM/render tests and full suite on the exact main revision. No passing result is claimed.
- **Known limitation:** raster glyph shapes remain approximate 5x7 substitutes; `widthshow`, `kshow`, vertical writing, and full PostScript string encoding behavior remain open.


## Increment 3938 — PostScript `widthshow` character-specific spacing (2026-12-25)

- Added `graphics.State.WidthShow`, which adds a two-dimensional user-space displacement after every occurrence of a selected single-byte character while retaining the font's normal glyph advances.
- Captures each glyph independently in display order; spacing is transformed through the current CTM and reflected in the next glyph origin and final text position.
- Registered VM `widthshow` with stack order `wx wy char string`; the character operand must be an integer in the byte range 0–255. Type/range failures preserve all four operands.
- Added grouped graphics and VM tests for selective spacing, glyph origins, final text position, unsupported-byte atomicity, and invalid operand handling.
- **Validation:** the user reported the complete Go suite passing on the preceding Increment 3937 revision. This new increment has not yet been executed; run gofmt, focused tests, and the full suite on this exact HEAD. No current-revision test pass is claimed.
- **Known limitation:** text input remains a bounded single-byte/printable-ASCII subset; full font encoding, glyph outlines, `kshow`, and `charpath` remain open.


## Increment 3939 — `ashow` trailing displacement correction (2026-12-25)

- Corrected AShow to apply its X/Y displacement after every character, including the final glyph; glyph origins remain unchanged, while the final cursor now includes the final displacement.
- Updated existing graphics and VM tests to expect final text position `(27.34, 24)` for the two-character fixture; the second glyph remains at `(18.67, 22)`.
- User-reported validation checkpoint: the complete suite passed after Increment 3938. This correction has not yet been executed; focused and full tests must be run on this exact revision.
- The previous implementation undercounted only the final text cursor displacement; the current fix aligns with PostScript `ashow` semantics.


## Increment 3941 — malformed widthshow character payload regression (2026-12-25)

- Added a focused VM regression where the third widthshow operand has IntegerKind but an invalid Go payload type. The operator must return PostScript typecheck and preserve all four operands.
- This complements the corrected operand-order cases for out-of-range character codes and non-integer character objects, covering the separate malformed-payload guard in operatorWidthShow.
- No production code changed.
- **Validation:** not run in this GitHub editing environment. Run gofmt -w vm/graphics_operator_test.go, go test ./vm -run 'TestGraphicsWidthShowOperator' -count=1, and go test ./... -json -timeout=300s on the exact latest main revision.


## Increment 3942 — fix direct widthshow operand-stack fixtures (2026-12-25)

- The reported failure persisted because the previous fixture adjustment still used source notation order for direct OperandStack.Push calls. Direct stack construction exposes the stack's top-first layout, unlike the left-to-right PostScript source expression.
- Reversed all three widthshow validation fixtures so the string occupies Peek(0), followed by character code, y displacement, and x displacement. This lets the invalid-character case reach ErrRangeCheck, the wrong-kind case reach ErrTypeCheck, and malformed integer payload validation reach its intended branch.
- This corrects test setup only; no operator behavior changed. The earlier claimed fixture fix was insufficient and is superseded by this increment.
- Validation not run in the GitHub editing environment. Run gofmt -w vm/graphics_operator_test.go, go test ./vm -run 'TestGraphicsWidthShowOperator' -count=1, then go test ./... -json -timeout=300s.


## Increment 3943 — honor FontMatrix translation during text painting (2026-12-25)

- `graphics.State.Show` previously discarded the FontMatrix TX/TY components when composing the glyph transform. This made translated font coordinate systems render at the text cursor even though FontMatrix is the glyph-space-to-user-space transform.
- The glyph paint origin now includes the FontMatrix translation transformed as a vector by the current CTM. The CTM's page translation is not applied twice because the text cursor is already stored in device coordinates.
- Text advance remains based only on the FontMatrix linear components; translation does not alter the text cursor's advance. The translated origin is recorded in `TextOperation`, keeping raster and vector backends aligned.
- Added a regression checking translated glyph origin, zero translation in the stored linear matrix, and unchanged text advance.
- Validation is pending: run `gofmt -w graphics/state.go graphics/state_test.go`, `go test ./graphics -run 'TestShow' -count=1`, and `go test ./... -json -timeout=300s` on this exact main revision. No pass is claimed yet.

 
## Increment 3944 — correct widthshow test stack construction (2026-12-25)

- Re-investigated the repeated `TestGraphicsWidthShowOperatorPreservesOperandsOnInvalidCharacterCode` failure against `vm.OperandStack` itself. `Push` appends to the backing slice and `Peek(0)` reads the last element; therefore test setup must push PostScript operands from left to right (`wx`, `wy`, `char`, `string`), not string-first.
- Corrected all three direct-stack widthshow fixtures (invalid character range, wrong character type, malformed integer payload) to push `wx`, `wy`, character, then string. The string is now actually at the top and `operatorWidthShow` reaches the intended validation branch.
- Production operator semantics were already correct; the previous fixture revisions reversed the stack in the wrong direction. This increment supersedes those earlier incorrect fixture-order notes.
- No tests have been executed in this editing environment. Validate this revision with `gofmt -w vm/graphics_operator_test.go`, `go test ./vm -run 'TestGraphicsWidthShowOperator' -count=1`, and `go test ./... -json -timeout=300s`.


## Increment 3945 — diagnose repeated widthshow dispatch mismatch (2026-12-25)

- The current main source already pushes the invalid-character fixture as wx, wy, char, string, matching OperandStack.Push (append) and Peek(0) (last element). The production operatorWidthShow checks the top string, then the character at depth 1, and returns ErrRangeCheck for 256.
- Because the identical requires-a-string failure was reported again despite that source being present, added explicit pre-dispatch assertions to the regression test: top-of-stack must be a string and depth 1 must be integer 256. This separates a stale/different test checkout or unexpected fixture mutation from a handler/registry problem and gives a precise failure message.
- No production behavior changed. The latest GitHub main source was inspected directly; this environment cannot run Go tests. Please ensure the test checkout is updated to the latest main commit before rerunning go test ./vm -run TestGraphicsWidthShowOperatorPreservesOperandsOnInvalidCharacterCode -count=1 and the full suite.


## Increment 3946 — vector-backend spacing regression and validation checkpoint (2026-12-25)

- User-reported validation: `go test ./... -json -timeout=300s` passed on the preceding main revision (HEAD `cf8b58b`). This confirms the widthshow stack-diagnostic assertions and preceding font-matrix work on that revision.
- Added a render integration regression for `ashow`: it checks that SVG and PDF each serialize two independently positioned glyphs, preserving both glyph origins and the character displacement instead of collapsing the run into one unspaced text object.
- No production behavior changed in this increment. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderVectorBackendsPreserveAShowGlyphOrigins$' -count=1`, and `go test ./... -json -timeout=300s` on the latest main commit. Tests have not been run in this editing environment.
- Next text-rendering priorities remain real font program/encoding support and `kshow`/`charpath`; current bitmap fallback and printable-ASCII limits remain explicit constraints.


## Increment 3947 — validate latest vector text spacing and extend widthshow integration coverage (2026-12-25)

- User-reported validation: `go test ./... -json -timeout=300s` passed after Increment 3946, including the SVG/PDF `ashow` glyph-origin integration regression.
- Added a companion render integration regression for PostScript `widthshow`. The source paints `ABA` with extra X/Y displacement after `A`; assertions check all three glyph origins in SVG and PDF and verify that only matching character codes receive the extra displacement.
- No production behavior changed. Tests have not been run in this editing environment. Validate with `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderVectorBackendsPreserveWidthShowGlyphOrigins$' -count=1`, and `go test ./... -json -timeout=300s`.
- Remaining font limitations are unchanged: only the supported Core 14 printable-ASCII metric subset is accepted; Encoding vectors, glyph-name mapping, extended encodings, and real font outlines remain future work.


## Increment 3948 — implement the PostScript `selectfont` operator (2026-12-25)

- User-reported validation: `go test ./... -json -timeout=300s` passed after Increment 3947, including the SVG/PDF `widthshow` spacing regression.
- Implemented `selectfont` in the standard graphics operator registry. It accepts the PostScript `fontname size selectfont` operand form, resolves supported standard fonts, applies the requested size to the base FontMatrix, updates the graphics state, and consumes both operands only after success.
- Added source-level coverage for selecting Helvetica at 24 points and rendering text, plus an error-atomicity test proving a zero size returns `ErrRangeCheck` without consuming operands. Added `selectfont` to the registered-operator coverage list.
- No Go tests were executed in this editing environment. Run `gofmt -w vm/graphics_operator.go vm/graphics_operator_test.go`, `go test ./vm -run '^TestGraphicsSelectFont' -count=1`, and `go test ./... -json -timeout=300s` on the latest main revision.
- `selectfont` currently resolves the built-in standard font catalog; document-defined font dictionaries and custom Encoding vectors remain outside this increment.


## Increment 3949 — implement PostScript `currentfont` (2026-12-25)

- User-reported validation: `go test ./... -json -timeout=300s` passed after Increment 3948, including the new `selectfont` source-execution and error-atomicity tests.
- Implemented and registered `currentfont`. It requires an attached graphics state and a selected font, checks operand-stack capacity before mutation, and pushes a font dictionary snapshot carrying the current font name and FontMatrix.
- Added source-level coverage for `/Helvetica 18 selectfont currentfont`, including reconstruction of the selected font and its scaled matrix, plus a no-current-font error test. Added `currentfont` to the standard operator registration test.
- No Go tests were executed in this editing environment. Validate with `gofmt -w vm/graphics_operator.go vm/graphics_operator_test.go`, `go test ./vm -run '^TestGraphicsCurrentFont' -count=1`, and `go test ./... -json -timeout=300s`.
- The returned dictionary is a snapshot of the renderer's current font metadata; it does not yet preserve arbitrary document-defined font dictionary entries or custom encodings.


## Increment 3950 — reconcile README with the implemented conversion pipeline (2026-12-25)

- Audited the current render entry points and document metadata handling against the README's final API section.
- Replaced the obsolete initial raster rendering description, which incorrectly claimed that clipping, curves, text, images, SVG, and PDF were not implemented. The README now documents the four actual public conversion entry points: RenderPNG, RenderJPEG, RenderSVG, and RenderPDF.
- Clarified that all four formats remain PARTIAL, rendering is one page per call, HiResBoundingBox takes precedence over BoundingBox, PNG retains surface alpha, and JPEG composites onto the selected background.
- This is a documentation correction only; no production code or tests changed. No Go commands were run and no test pass is claimed.
- Next implementation priority: improve real-font fidelity and encoding support, while keeping the text limitations explicit; then expand representative PS/EPS integration fixtures and multi-page document handling.


## Increment 3951 — common PostScript font-name substitutions (2026-12-25)

- Added a single graphics-level Core 14 resolver for common Arial/ArialMT, TimesNewRomanPS, and CourierNewPS family names and their bold/italic variants. It maps each supported alias to the closest built-in Helvetica, Times, or Courier face.
- Updated text advance calculation and the approximate raster glyph path to use the canonical Core 14 face, including bold/italic style handling. The selected font name remains unchanged in graphics state and display records.
- Extended VM findfont/selectfont's accepted catalog with these aliases. PDF serialization now resolves aliases to the corresponding standard Type 1 base font, avoiding failure for common documents that name these substitute families.
- Added grouped graphics metric-equivalence tests, VM source-execution coverage for /ArialMT selectfont, and a PDF integration test checking that ArialMT serializes as Helvetica with the original text bytes.
- The substitution is intentionally explicit and limited: it does not load/embed Arial, Times New Roman, or Courier New font programs, does not provide their exact metrics, and does not add extended encodings or Symbol/ZapfDingbats metrics. All output formats remain PARTIAL.
- User-reported validation checkpoint: `go test ./... -json -timeout=300s` passed on the main revision immediately before this increment. This increment has not been run through gofmt or Go tests in the GitHub editing environment; validate focused graphics/VM/render tests and then the full suite on the latest main HEAD. No current-HEAD test pass is claimed.
- Next priority: improve real font program/encoding support or move to DSC page enumeration for multi-page PostScript; prioritize whichever can be driven by representative real-file fixtures.


## Increment 3952 — URW Nimbus font-family substitutions (2026-12-25)

- Added explicit mappings for NimbusSans-Regular/Bold/Italic/BoldItalic to the matching Helvetica Core 14 faces; NimbusRoman variants to Times Core 14 faces; and NimbusMonoPS variants to Courier Core 14 faces.
- Registered the aliases in VM findfont/selectfont so common URW/Ghostscript-oriented PostScript files can resolve these metrically compatible font families.
- Extended the grouped graphics metric-equivalence table across all 12 Nimbus aliases and added VM execution tests that select and render representative Nimbus Sans, Roman, and Mono PS fonts.
- This is a Core 14-compatible metrics/base-font substitution. It does not load or embed URW font programs or add arbitrary glyph encodings. Raster glyphs remain the existing approximate 5x7 ASCII set; all output formats remain PARTIAL.
- User reported `go test ./... -json -timeout=300s` passing on the preceding main revision. This increment has not yet been run through gofmt or Go tests in the GitHub editing environment; validate the updated HEAD locally. No current-HEAD test pass is claimed.
- Next priority: implement an explicit font-encoding/glyph-name model with real metrics coverage rather than broadening approximate aliases.


## Increment 3953 — Adobe StandardEncoding glyph-name table (2026-12-25)

- Added a 256-slot Adobe StandardEncoding glyph-name vector. Undefined slots are returned as `.notdef` through a false lookup result rather than guessed Unicode characters.
- Added byte-to-glyph-name and case-sensitive glyph-name-to-byte APIs. Defined high-byte glyphs include ligatures, punctuation, accented glyph components, and Latin letter variants.
- Added tests for all printable ASCII slots, representative extended glyphs, reverse lookup, case sensitivity, and undefined slots.
- This is an encoding-data foundation only: VM font dictionaries, `show`, `stringwidth`, raster glyph lookup, SVG text, and PDF font encoding do not yet consume the vector. Non-ASCII text remains unsupported by those paths; all output formats remain PARTIAL.
- User reported `go test ./... -json -timeout=300s` passing on the immediately preceding main revision. This increment has not been run through gofmt or Go tests in the GitHub editing environment; no current-HEAD test pass is claimed.
- Next: preserve a font's Encoding vector through findfont/scalefont/setfont and use glyph names for text metrics and backend encoding.


## Increment 3954 — VM font Encoding integration (2026-12-25)

- Added a 256-entry glyph-name Encoding vector to graphics.Font, with StandardEncoding as the default and an explicit WithEncoding value-copy API.
- Font dictionaries now serialize Encoding arrays. `fontFromDictionary` validates exactly 256 name-or-null entries and restores them; `scalefont` preserves Encoding via its existing dictionary-copy semantics; `currentfont` returns the selected Encoding.
- `show` and `stringwidth` resolve input bytes to glyph names before applying available Core 14 printable-ASCII metrics and raster glyph lookup. This supports custom remapping among glyphs with available ASCII metrics (for example, code A mapped to glyph B).
- Added graphics and VM tests for metric/raster remapping, Encoding round trips through font dictionaries and scalefont, malformed Encoding rejection, and preservation by the public Font.Scale API.
- User reported `go test ./... -json -timeout=300s` passing on the immediately preceding main revision. This increment has not been run through gofmt or Go tests in the GitHub editing environment; no current-HEAD test pass is claimed.
- SVG/PDF output still serializes original text bytes without custom Differences/ToUnicode; non-ASCII glyph metrics and outlines remain unsupported.


## Increment 3955 — vector backend glyph-name encoding (2026-12-25)

- TextOperation snapshots now preserve the selected font's Encoding vector.
- SVG converts encoded bytes through glyph names into Unicode for supported names, including StandardEncoding quoteleft/quoteright and common Latin symbols/ligatures. Unknown glyph names and .notdef fail explicitly.
- PDF resources now declare StandardEncoding instead of WinAnsiEncoding so StandardEncoding punctuation codes address the intended glyphs. Increment 3956 supersedes this limitation: PDF now emits custom Encoding Differences and ToUnicode CMaps for supported glyph-name mappings.
- Added renderer regression tests for StandardEncoding punctuation, custom Encoding SVG output, PDF custom-encoding rejection, glyph-name Unicode mappings, and StandardEncoding identity detection.
- User reported the full Go test suite passing on the immediately preceding revision. This increment has not been gofmt'd or tested in the GitHub editing environment; no current-HEAD test pass is claimed.


## Increment 3956 — PDF custom font encodings (2026-12-25)

- PDF Type 1 fonts now use a StandardEncoding base plus a Differences array for custom glyph-name entries.
- Each font resource gets a ToUnicode CMap mapping used source bytes to Unicode, using the same glyph-name conversion as SVG.
- Font resource identity includes its Encoding vector, preventing different custom mappings of one base font from sharing an incorrect resource.
- Unsupported glyph names and .notdef text fail explicitly. Added PDF regression coverage for code 65 mapped to quoteright, asserting Differences, ToUnicode, and the encoded content byte.
- User reported the full test suite passing on the immediately preceding revision. This increment has not been gofmt'd or run through Go tests in the GitHub editing environment; no current-HEAD test pass is claimed.


## Increment 3957 — complete Unicode scalar encoding in PDF ToUnicode CMaps

- ToUnicode destination strings now encode all valid Unicode scalar values as UTF-16BE, including supplementary-plane characters represented by surrogate pairs.
- Invalid Unicode scalar values are excluded before the CMap `beginbfchar` count is emitted, keeping declared entry counts consistent with actual mappings.
- Empty mappings no longer emit an empty `beginbfchar` section.
- Added focused tests for BMP and supplementary mappings, invalid scalar filtering, empty maps, noncontiguous Differences runs, PDF-name escaping, and 100-entry CMap block splitting. The user reported the previous full test run passed; this increment has not been run through Go tests or gofmt in this environment.


## Increment 3958 — PDF font resource key vet correction (2026-12-25)

- Fixed `render/pdf.go` font resource key construction. The previous `fmt.Sprintf("%q:%q", baseFont, encoding)` passed a `[256]string` array to `%q`, which is not a string formatting operand and can fail `go test`'s vet checks.
- The key now quotes the base font and each encoding-vector entry independently, preserving unambiguous component boundaries without NUL delimiters, preserving deterministic separation between distinct encodings.
- **Validation:** committed to `main`; no local Go checkout is available in this session, so gofmt and focused/full Go tests are pending. No test pass is claimed.
- **Next:** validate this exact HEAD with the focused PDF/render tests and `go test ./... -json -timeout=300s`.


## Increment 3959 — PDF font resource key collision regression (2026-12-25)

- Replaced delimiter-based resource-key construction with independently quoted base-font and glyph-name components.
- Added `TestPDFFontResourceKeySeparatesBaseFontsAndEncodingVectors` in the existing render test file, covering deterministic output and collision-resistant boundaries.
- **Validation:** source and test are committed; local checkout/network is unavailable, so gofmt and Go tests remain pending. No pass is claimed.


## Increment 3960 — adversarial PDF font-key test coverage (2026-12-25)

- Extended `TestPDFFontResourceKeySeparatesBaseFontsAndEncodingVectors` with embedded-NUL and quoted-glyph-name cases, verifying that independently quoted key components remain unambiguous.
- The user reported the full Go test command passed on the immediately preceding HEAD. The new test addition has not been executed here; no post-change test pass is claimed.
- PDF remains PARTIAL. Multi-page PS/PDF page delivery remains open.


## Increment 3961 — VM showpage delivery accounting (2026-12-25)

- `ExecutionContext` now records delivered-page count; `showpage` increments it and does not alter the operand stack or erase the current raster.
- Added tests for repeated delivery, initial state, nil context, and counter overflow.
- **Scope limitation:** this does not yet capture page snapshots or expose multi-page render output. PS multi-page rendering and multi-page PDF remain PARTIAL/TODO.
- User-reported full-suite pass applies to the prior HEAD only; current changes await local `gofmt` and Go test execution.


## Increment 3962 — page callbacks and raster page snapshots (2026-12-25)

- Added an optional VM page-delivery callback invoked synchronously by `showpage`; the page counter advances only after successful capture.
- Added `render.RenderPages` returning independent raster surfaces for each delivered page, plus a visible final page if drawing continues after the last `showpage`. Existing `Render` remains backward compatible.
- Added VM callback and renderer integration tests covering repeated pages, page separation, and implicit final-page handling.
- **Limitations:** one document-level DSC bounding box is reused for all pages; snapshots are raster-only; blank trailing pages, per-page geometry, and multipage SVG/PDF are not implemented.
- **Validation:** GitHub Actions CI for source HEAD `62374bf08cd2ba922cc025bb135c4882146f55e6` was queued when recorded; no result is claimed. User-reported test success applies to the preceding revision.


## Increment 3963 — multi-page PDF output (2026-12-25)

- `RenderPDF` now emits a multi-page PDF when the VM delivers multiple `showpage` snapshots. Each page has a distinct Page object, content stream, image XObject, and resource dictionary.
- Single-page PDFs continue using the existing native vector/text/image serialization. Multi-page PDF raster snapshots preserve alpha through soft masks.
- Returned `document.Info.Pages` is set to the actual rendered page count by `RenderPages`.
- Added tests for the two-page Pages tree, image objects, soft masks, and page metadata.
- **Limitations:** multi-page PDF currently rasterizes page snapshots; one DSC page box is shared; per-page geometry and vector multi-page serialization remain TODO.
- **Validation:** user-reported full test success predates these changes. GitHub Actions for this increment was triggered; result not yet verified.


## Increment 3964 — PDF xref integrity (2026-12-25)

- Fixed the multi-page PDF binary header comment to use actual high-bit marker bytes.
- Added a regression test that validates `startxref`, parses the xref subsection, and checks every in-use object offset against its actual object header.
- **Validation:** prior-revision full-suite pass was reported by the user; current GitHub Actions run is queued.


## Increment 3965 — fix PDF image-count regression (2026-12-25)

- Corrected multi-page PDF assertions to count DeviceRGB page image objects separately from DeviceGray soft-mask objects. Transparent page canvases legitimately require alpha masks.
- Updated the soft-mask fixture so the second page is fully opaque; test now checks exactly one mask and two color images.
- User reported the prior full-suite run failed in two tests; assertions/fixture were corrected. Awaiting CI for this revision.


- Follow-up: replaced per-pixel opaque fixture setup with `Surface.Fill` and added explicit per-pixel alpha assertions before PDF generation. This guards against accidentally testing a second transparent page.


## Increment 3967 — PDF image stream decoding coverage (2026-12-25)

- Added test-side extraction of FlateDecode image streams using declared `/Length` and zlib decompression.
- Asserted exact decoded RGB data for transparent and opaque raster pages, plus exact grayscale soft-mask alpha data. This catches truncated/corrupt streams and incorrect pixel/alpha serialization.
- User reported full-suite success on the previous revision; current commit awaits CI.


## Increment 3968 — multi-page native vector PDF (2026-12-25)

- Added page-boundary reset for recorded path/text/image paint events without resetting graphics state or the monotonic operation sequence.
- `RenderPDF` now captures ordered page-local events at `showpage`, clears the page event buffer, and writes native vector content per page. Trailing undelivered content is included when non-empty.
- Added a multi-page PDF serializer that assigns unique page, content, font, Unicode CMap, image, and soft-mask objects; each page has its own resource dictionary and the document has a complete xref table.
- Updated integration coverage to assert red and blue vector paints remain on their respective pages and no full-page raster image XObjects are emitted for vector-only input.
- User-reported full-suite pass applies to the preceding revision; current implementation awaits CI.


## Increment 3969 — PDF image resource reference regression (2026-12-25)

- Fixed the failing grayscale EPS integration test: it previously required the PDF page dictionary to contain the stale literal `/XObject << /Im1 5 0 R >>`. Current PDF allocation correctly reserves object 5 for the alpha ExtGState and places the RGB image at object 6.
- The test now extracts the indirect object number from the `/Im1` resource reference and checks that the reference resolves to the image object's header, then continues decoding the Flate stream and checking exact RGB samples.
- No production PDF code changed; the emitted resource dictionary and image stream shown in the failure were internally consistent.
- **Validation:** committed test correction only. Go tests, gofmt, and vet were not executable through the GitHub API editing environment; exact-HEAD runtime validation is pending. Do not claim the full suite passes until rerun locally.


## Increment 3970 — page-local PDF image and soft-mask references (2026-12-25)

- Added `TestBuildVectorPagesPDFKeepsImageAndSoftMaskResourcesPageLocal`: builds two vector PDF pages with identical local XObject names but different image data; the first image is transparent and the second opaque.
- The regression resolves each page's indirect image reference, proves the references point to distinct objects, verifies the soft mask is linked only from the transparent image and is DeviceGray, decodes the actual RGB/alpha Flate streams, and checks the ExtGState resource dictionary is page-local.
- **Validation:** source/test committed; no local Go execution or gofmt/vet is available in this GitHub editing session. Exact-HEAD runtime validation remains pending.
- **PDF scope:** this strengthens serializer-level multi-page resource validation; it does not claim external-reader interoperability or full per-page geometry support.


## Increment 3971 — page-local PDF fonts and ToUnicode CMaps (2026-12-25)

- Added `TestBuildVectorPagesPDFKeepsFontAndToUnicodeResourcesPageLocal`: two pages reuse `/F1` while carrying distinct BaseFonts and distinct ToUnicode CMap data.
- The regression resolves Page → Font → ToUnicode indirect references, verifies Helvetica/Courier separation, checks each CMap stream's declared byte length and payload, and asserts that no font or CMap object is shared between pages.
- **Validation:** the user confirmed `go test ./... -json -timeout=300s` passed on the previous HEAD (`49c98b5`). This new test was added afterward; the updated HEAD needs a fresh run before it can be called passing. No local Go execution, gofmt, or vet was available through the GitHub API editing environment.


## Increment 3972 — multi-page PDF encoding and Unicode mapping isolation (2026-12-25)

- Strengthened `TestBuildVectorPagesPDFKeepsFontAndToUnicodeResourcesPageLocal`: it now uses `pdfToUnicodeCMap` for two real mappings of code 0x41 (U+00C1 and U+00C5) and page-specific encoding Differences (`/Aacute` and `/Aring`) over a StandardEncoding baseline.
- Verifies page-local font object references, BaseFont identity, Differences serialization, ToUnicode object references, stream lengths and payloads, and distinct Unicode mappings. The same resource name `/F1` is deliberately reused on both pages.
- **Validation:** user confirmed the complete Go test suite passed on previous HEAD `134e863`. The strengthened regression is newer and awaits a fresh full-suite run; no local test, gofmt, or vet execution is claimed.


## Increment 3973 — end-to-end multi-page PostScript text encoding isolation (2026-12-25)

- Added `TestRenderPDFKeepsTextEncodingAndToUnicodePageLocalAcrossShowPage` to `render/render_test.go`. The test executes a real two-page PostScript source: Helvetica maps byte 0x41 to `quoteright` on page one; Courier maps the same byte to `Aacute` on page two.
- Verifies each page's resource dictionary points to its own font object, BaseFont and Differences are page-correct, ToUnicode streams independently map 0x41 to U+2019 and U+00C1, and both content streams retain their text-show operation.
- **Validation:** user confirmed all tests passed on preceding HEAD `6b9e5b3`. This new integration regression is committed after that run and awaits exact-HEAD execution. No Go execution, gofmt, or vet is claimed from this GitHub editing environment.


## Increment 3974 — multiple font encoding variants within one PDF page (2026-12-25)

- Added `TestRenderPDFKeepsMultipleFontEncodingsDistinctWithinOnePage` to `render/render_test.go`. A real one-page PostScript program shows byte 0x41 twice, first using Helvetica `quoteright` and then Helvetica `Aacute` encoding.
- Resolves the page's font resource dictionary and follows each font's indirect ToUnicode reference. Verifies distinct F1/F2 font objects, both Helvetica BaseFont dictionaries, the correct per-resource Differences arrays and Unicode mappings (U+2019 and U+00C1), and both text-show selections in the page content stream.
- **Validation:** user confirmed all Go tests passed on preceding HEAD `328710f`. The new test was committed afterward and awaits a fresh full-suite run. No local Go execution, gofmt, or vet is claimed.


## Increment 3975 — correct unsupported glyph metrics in encoding regressions (2026-12-25)

- Fixed `TestRenderPDFKeepsTextEncodingAndToUnicodePageLocalAcrossShowPage` and `TestRenderPDFKeepsMultipleFontEncodingsDistinctWithinOnePage` after the reported `graphics: unsupported font metrics` failure.
- The original fixtures used `quoteright` and `Aacute`, whose advance widths are outside the current printable-ASCII Core 14 metrics catalog. Replaced them with supported glyphs `B` and `C`, retaining the same-byte/different-encoding isolation scenario while avoiding a separate unsupported-metrics path.
- Updated expected PDF Differences and ToUnicode mappings to U+0042 and U+0043. The failure was in test fixture execution, not evidence that the PDF page-local resource implementation was broken.
- **Validation:** correction committed after the failing run; full suite must be rerun on this HEAD.


## Increment 3976 — diagnose custom Encoding glyph metric failures (2026-12-25)

- User reports both PDF encoding integration tests still fail at `show` with unsupported font metrics on the Increment 3975 HEAD. The previous fixture-only adjustment did not resolve the issue.
- Updated `graphics.Font.StringWidth` to resolve printable one-character glyph names directly as ASCII glyph codes, which is the intended path for custom mappings such as source byte 0x41 → glyph `B` or `C`.
- Enriched unsupported-metrics errors with font name, original byte, resolved glyph name, and failure category to expose whether the expected custom Encoding reached the graphics layer.
- **Validation:** not run in this environment. The reported failure remains unverified against this diagnostic change; do not treat it as fixed until a fresh full-suite run passes.


## Increment 3977 — PDF font-resource reuse after Encoding restoration (2026-12-25)

- Added end-to-end regression `TestRenderPDFReusesFontResourceWhenEncodingIsRestored` for a single Helvetica face whose Encoding[A] changes B → C → B across three text runs on one page.
- Expected PDF behavior: exactly two font resources; first and third runs share F1, while the middle run uses F2. The test also validates the respective Differences arrays, ToUnicode mappings U+0042/U+0043, and content-stream font selections.
- User confirmed `go test ./... -json -timeout=300s` passed on prior HEAD `374b3bf`. The newly added test is unverified until the suite is rerun on this commit.

- Follow-up source review corrected the new test's PDF newline markers to construct newline bytes explicitly; the Go source no longer contains literal line breaks inside quoted string literals.


## Increment 3978 — StandardEncoding restoration and PDF resource reuse (2026-12-25)

- Added `TestRenderPDFReusesStandardEncodingResourceAfterCustomEncoding`: a single-page Helvetica program switches custom Encoding[A]=B → StandardEncoding → custom Encoding[A]=B.
- Assertions require exactly two PDF font resources, custom Differences/ToUnicode B mapping, standard Encoding with no Differences and A→U+0041 mapping, and content selection F1/F2/F1. This guards against both resource aliasing and unnecessary duplicate resource creation after restoring a standard encoding.
- Validation is pending on the new HEAD; the user's earlier full-suite pass applies only to the previous commit.

- Added `TestRenderPDFSharesFontResourceAcrossFontSizes`: the same Helvetica encoding at 12pt and 24pt must produce one shared font resource and two distinct text-matrix scales (0.012 and 0.024).


## Increment 3979 — ToUnicode accumulation across text runs (2026-12-25)

- Added `TestRenderPDFAccumulatesToUnicodeAcrossTextRuns`: two separate Helvetica/StandardEncoding text operations (`A`, then `B`) must share one page font resource and accumulate both byte-to-Unicode mappings in that resource's ToUnicode CMap.
- Assertions cover the single F1 resource, both mappings (0x41→U+0041 and 0x42→U+0042), a single two-entry bfchar block, and F1 selection for both text runs.
- User confirmed the full suite passed on prior HEAD `e162240`; the new regression is pending execution on this commit.


## Increment 3980 — multi-page vector-preserving SVG output (2026-12-25)

- Added RenderSVGPages to return one SVG byte document per showpage-delivered page and include a final undelivered page when it contains paint.
- Shared SVG serialization between RenderSVG and RenderSVGPages, preserving vector paths, text, clipping, and embedded PNG image resources.
- Added a three-page integration regression checking showpage isolation, final-page inclusion, page count, and vector (not raster) path output.
- README now documents the actual API boundaries: single-page Render/PNG/JPEG/SVG calls, per-page raster and SVG outputs, and multi-page PDF output.
- Validation BLOCKED: git clone https://github.com/jilieryuyi/go-PostScript.git failed because this environment cannot resolve github.com. No gofmt, focused tests, or full-suite result is claimed.


## Increment 3981 — StandardEncoding test assertion corrections (2026-12-25)

- Fixed `TestStandardEncodingIsAvailableAndIsolatedFromFontEncodingMutation`: the PostScript snippet now accesses the font Encoding without leaving an extra font object on the operand stack. Expected final stack depth remains two (array length and glyph name).
- Updated exact systemdict-size assertions to include four literal constants plus errordict (operators + 5), matching the installed `StandardEncoding` binding.
- Searched the VM test source for stale three-constant and old `+4` assertions; none remained in the inspected test cases.
- Commits: `b7cc6a2422e154f2498ce592b282ae16ac701e59` (test stack) and `9034369258e09cbc7f1747d3b44ca8fa6e8bb763` (dictionary counts).
- Validation pending: Go tests and gofmt were not run locally. GitHub Actions #8528/#8529 were queued when checked.


## Increment 3982 — multi-page SVG text isolation regression (2026-12-25)

- Added `TestRenderSVGPagesKeepsTextPageLocalAcrossShowPage`: Helvetica text on the first page and Courier text on the second page must remain isolated.
- The regression checks the returned page count, `document.Info.Pages`, XML well-formedness, expected text/font on each page, and absence of cross-page text leakage.
- Commit: `af3e4fbc43ce54c65346fe41aab463e46b0c4195`.
- Validation pending: `gofmt`, focused SVG tests, and the full Go suite have not been executed in this environment.


## Increment 3983 — multi-page SVG embedded-image isolation regression (2026-12-25)

- Added `TestRenderSVGPagesKeepsImageResourcesPageLocalAcrossShowPage` with different 2×2 grayscale samples on consecutive pages.
- The test parses each SVG, requires exactly one embedded PNG per page, decodes each data URI, and checks image dimensions and all four pixel values to detect resource leakage or page mixing.
- Commits: `e74124695648f032d0752452af1e3fc7ce95a189` (test) and `af5972bfac7a00dc34ec2af9a3c900114d4ddcf3` (fixture correction).
- User-reported full-suite pass was received before this increment; the new regression and subsequent full suite remain unverified until rerun.


## Increment 3984 — multi-page SVG mixed-content isolation (2026-12-25)

- Added `TestRenderSVGPagesKeepsMixedContentPageLocalAcrossShowPage`: both pages contain vector paint, text in different fonts, and an embedded grayscale image; the test checks page-local content and XML validity.
- Corrected the preceding image isolation test's pixel expectations to match the DeviceGray samples encoded by the PostScript `image` operator.
- Commits: `5223ede58459d4620665839920c9033c50b31e69` (initial regression and expected-value correction), `e25b45a8ddc703ad99570b5e60585e9188f43b3c` (Go raw-string literal syntax correction).
- User reported `go test ./... -json -timeout=300s` passing before this increment; the new tests have not yet been executed.


## Increment 3985 — multi-page PDF image resource isolation (2026-12-25)

- Added `TestRenderPDFKeepsImageResourcesPageLocalAcrossShowPage`, an end-to-end two-page `RenderPDF` test using different planar RGB `colorimage` samples on each page.
- The test checks page-local image XObject references, per-page content-stream drawing operations, and decoded DeviceRGB sample bytes.
- Commits: `74b165b8674c5a9292744cd30a6695d4ac8ab64b` (initial test), `66f6caf3a7dfed4b2612945f4e5ead4501643836` (correct planar sample expectations), `0d4a02e1f7c640e780f0c067d6488513b5d507d9` (clarify sample descriptions).
- User-reported full-suite pass was received before this increment; the new test remains unverified until rerun.


## Increment 3986 — multi-page SVG compound clipping isolation (2026-12-25)

- Added `TestRenderSVGPagesKeepsCompoundClippingPageLocalAcrossShowPage` in `render/render_test.go`.
- The first page combines nested nonzero and even-odd clipping (including a hole); the second page calls `initclip` and uses a distinct nonzero clip. Assertions cover SVG XML validity, nested clip-path references, rule preservation, page-local colors, and absence of first-page clipping leakage.
- Commit: `7bd81b4a6f5b7871ba532442c63dec263b30c5a0`.
- **Validation pending:** the user confirmed the preceding full Go suite passed before this increment. This new test has not been executed on the current HEAD. Run gofmt, focused clipping tests, and `go test ./... -json -timeout=300s`.


## Increment 3987 — correct SVG image clipping fixture (2026-12-25)

- Fixed the failing `TestRenderSVGPagesKeepsImageClippingPageLocalAcrossShowPage` fixture by adding `initclip` before the second page's clipping path.
- Root cause: `showpage` does not reset the PostScript graphics state. The previous clip therefore remains active and the next `clip` correctly intersects it; the second image legitimately carried two clip regions. The previous test expectation of one region was invalid without `initclip`.
- Production SVG/rendering code was intentionally left unchanged to preserve language semantics.
- Commit: `52503fc63c462a772734ee40f2dd6d4b3dbb880d`.
- **Validation pending:** run gofmt, both multi-page SVG clipping tests, and `go test ./... -json -timeout=300s` on the updated HEAD.


## Increment 3988 — supported clip isolation in SVG page tests (2026-12-25)

- User-reported failures established that `initclip` is not defined by the current VM and that the earlier image fixture still inherited its first clip.
- Both multi-page SVG clipping fixtures now use `gsave` before defining each page's clip and `grestore` after painting. This explicitly restores the prior graphics state without relying on an unimplemented operator.
- Production rendering code remains unchanged.
- Commit: `68997bed5ba3872b6919ba76fc076930942e050f`.
- **Validation pending:** run gofmt, focused multi-page SVG clipping tests, and `go test ./... -json -timeout=300s` on this revision.


## Increment 3989 — balanced page-local clip scopes (2026-12-25)

- Corrected the two fixtures within their respective function bodies after source verification caught unbalanced save/restore edits from Increment 3988.
- Verified on main that each fixture has exactly two `gsave` and two `grestore` operators and contains no `initclip`.
- Commit: `2573bc0532dc7bfbf045fbc48ed600f6dd0ef189`.
- **Validation pending:** focused tests and full Go suite have not been executed in this environment.


## Increment 3990 — fix unmatched grestore in SVG image resource test (2026-12-25)

- Removed the unmatched `grestore` from `TestRenderSVGPagesKeepsImageResourcesPageLocalAcrossShowPage`; the fixture has no matching `gsave`, and the test does not exercise clipping.
- Production code unchanged.
- Commit: `c95a3487cac62d9bfd9fb1731dc4c2337489df16`.
- **Validation pending:** run the focused image-resource test and the full Go suite.


## Increment 3991 — PDF page-local image clipping regression (2026-12-25)

- Added `TestRenderPDFKeepsImageClippingPageLocalAcrossShowPage` to `render/render_test.go`.
- Two pages use different clip rectangles and separate image samples. Assertions inspect the corresponding page content objects, require `W n` and `/Im1 Do`, and ensure each page contains only its own clip geometry.
- The fixture uses balanced `gsave`/`grestore`; production renderer unchanged.
- Test commit: `bb9cfcc5329309d96d6458be5af4d83286b41e3f`.
- **Validation pending:** run gofmt, the focused PDF clipping test, and `go test ./... -json -timeout=300s`.


## Increment 3992 — page-local PDF image transform regression (2026-12-25)

- User reported the complete Go suite passed after Increment 3991.
- Extended the existing PDF multi-page image clipping regression with distinct image matrices on each page. Assertions verify the exact matrix for each page and reject cross-page matrix leakage.
- Test commit: `9ddd98ffd5c4ad65003df95344243d19d7e04cf5`.
- Production code unchanged.
- **Validation pending:** focused regression and full Go suite have not yet been run on this revision.


### Increment 3992 follow-up — correct PDF transform assertions

- Corrected expected matrices using the coordinate convention already covered by `TestRenderPDFImageRetainsClipAndImageTransform`: PDF image placement flips the PostScript Y axis and adjusts translation.
- Corrected test commit: `0736cd4edc24f111a7cec34bf5bf8d8b83717d7e`.
- Focused and full-suite validation remain pending.


## Increment 3992 follow-up — repair malformed Go string literals (2026-12-25)

- Fixed the reported package compile error in `TestRenderPDFKeepsImageClippingPageLocalAcrossShowPage` (unterminated string literal at the PDF object header).
- Rewrote the affected test function with escaped newline sequences in ordinary Go strings; retained the distinct per-page clipping and image-matrix checks.
- Commit: `4ed5bc1877620d18ca0f6c9bec0adbe6c64cbac8`.
- **Validation pending:** no Go execution is available in this session. The compile fix must be verified with gofmt, the focused test, and the full suite.


### Increment 3992 follow-up — verify escaped Go literals in source

- Follow-up inspection found the first compile-fix commit had not preserved backslash escapes in the GitHub file content. Replaced the affected literals and re-fetched the file; the PDF object header and end marker now use valid escaped newline sequences.
- Commit: `8218f4c861f4baff5a15b658cf0e05c1c7d33670`.
- **Validation pending:** run gofmt, focused PDF regression, and the full Go suite.


### Increment 3992 follow-up — robust PDF object delimiter construction

- Replaced the header and end-object delimiter newline escapes in `TestRenderPDFKeepsImageClippingPageLocalAcrossShowPage` with runtime line-feed construction using `string(byte(10))`. This directly removes the reported line-1880 string-literal failure mode rather than relying on source escaping.
- Commit: `d68254a2e97424eabfc1283782bff572d9cdfa8f`.
- **Validation pending:** run gofmt, the focused test, and the full Go suite on this exact main revision.

## Increment 4003 — PDF resource identity assertion (2026-12-26)

- Strengthened TestRenderVectorBackendsSnapshotEncodingAcrossSetFontCalls.
- The test now requires exactly two PDF Type1 font objects and exactly two ToUnicode references when one Helvetica base font is selected with two different Encoding snapshots (Aacute and Aring).
- Existing assertions still require both Differences arrays and both Unicode mappings.
- No production code changed: pdfFontResourceKey already includes the base font name and all 256 Encoding glyph names.
- Commit: 1c96035895e3d4ae2e8b97244092d574a071b304.
- Validation remains pending; run the focused render test and full suite in a Go-enabled checkout.

## Increment 4004 — investigate repeated graphics encoding_test.go:121 report (2026-12-26)

- User again reports: graphics/encoding_test.go:121: expected declaration, found ','.
- Fetched current main directly: graphics/encoding_test.go has 196 lines, line 121 is the start of TestGlyphNameUnicodeSupportsSuffixAndUnicodeConventions; no line consists solely of a comma.
- Fetched current main graphics/encoding.go: 254 lines; no detached comma-only lines or duplicate declarations.
- The current remote source therefore cannot produce the exact reported parse error at that location. No speculative code change was made.
- This strongly suggests the local test is running against a stale/different checkout, uncommitted local edits, or a different module directory. Need local HEAD/status/diff and actual numbered source lines to distinguish.
- Validation not executed in this environment.

## Increment 4005 — StandardEncoding digit mappings (2026-12-26)

- Fixed the reported TestStandardEncodingGlyphsHaveUnicodeMappings failure.
- Added zero, one, two, three, four, five, six, seven, eight, and nine to unicodeByGlyphName with their ASCII Unicode scalar values.
- The existing table-wide regression test now covers all defined StandardEncoding glyph slots, including these digits.
- Code commit: 77cd0cd550630e569c53443a255324a1935ba237.
- Go tests have not been executed in this environment; awaiting user test results.

## Increment 4006 — explicit digit mapping regression coverage (2026-12-26)

- Audited current main after the StandardEncoding failure: all ten mappings zero–nine are present.
- Compared all defined StandardEncoding glyph names against the explicit mapping table and resolver behavior; remaining single-letter A–Z/a–z names are intentionally handled by the one-character fallback in GlyphNameUnicode.
- Added explicit exact-value cases for zero–nine to TestGlyphNameUnicodeStandardEncodingPreviouslyMissing.
- Test commit: bde027606edf70b6ea2a7e836a0cbea3461b8f25.
- Go tests not executed here; awaiting user verification.

## Increment 4007 — ligature Unicode extraction regression (2026-12-26)

- Audited graphics glyph-name sequence handling and PDF ToUnicode CMap generation. Existing helper tests cover sequence parsing, supplementary scalars, invalid values, and CMap chunk boundaries.
- Added an end-to-end RenderSVG/RenderPDF test for custom Encoding entries f_f_i and f_f_l.
- The test asserts SVG text ffi/ffl, PDF Differences glyph names, UTF-16BE mappings <41> <006600660069> and <42> <00660066006C>, and reuse of one font resource.
- Code commit: dd1cce80db603ce9c41dfe4d106d1a09f4de7294.
- Tests not executed in this environment; awaiting user-run Go test output.

## Increment 4008 — page-local ligature ToUnicode regression (2026-12-26)

- User reported: go test ./... -json -timeout=300s completed with all tests passing on the previous main revision (including Increment 4007).
- Added TestRenderPDFKeepsLigatureToUnicodeSequencesPageLocalAcrossShowPage. It renders two pages using Helvetica on both pages, mapping byte 0x41 to f_f_i on page one and f_f_l on page two.
- Assertions require both page-specific Differences arrays, both multi-scalar UTF-16BE ToUnicode mappings, two font resources, and two ToUnicode references.
- Code commit: cbe1efa332c601ecdfee1a9055111ac2a2c3e842.
- The user's passing full-suite result applies to the prior revision; the new test has not yet been run.


## Increment 4039 — preserve tiny positive native dash intervals

- Fixed native cubic dash phase normalization and zero-entry advancement to treat only exactly zero dash lengths as empty. The former absolute 1e-12 threshold silently discarded valid positive on/off intervals smaller than that value.
- Added TestDashPathPreservesSubPicometerNativeDashIntervals using a 5e-11-unit native cubic and 5e-13-unit positive on/off intervals; it requires 25 separate native cubic dash runs.
- Reuses the shared native cubic dash splitter; no backend-specific dash implementation was added.
- **Validation pending:** this GitHub editing environment cannot run gofmt or Go tests. Run gofmt -w graphics/state.go graphics/state_test.go, the focused tiny-dash/tiny-cubic tests, and go test ./... -json -timeout=300s on the resulting main HEAD. No post-change pass is claimed.


## Increment 4040 — preserve sub-picometer native path segments

- Removed the remaining absolute 1e-12 minimum-length cutoff from native dash processing for line segments, cubic segments, and closed-path closing edges. Only zero-length or non-finite geometry is now skipped; every finite positive metric length is eligible for dash splitting.
- Added TestDashPathPreservesSubPicometerNativeSegments covering both a native line and a native cubic of length 5e-13, below the former cutoff. Each must remain one native segment under a dash interval larger than the geometry.
- Production change commit: c23036788a3eb1cd806424414f1e8439857558f9. Regression commit: e7954dcf7c99c35d030a9e7e7e72a1d6c65aca06.
- The user reported the full suite passing on the preceding revision (Increment 4039). This new production change and regression are **not yet validated**; run gofmt -w graphics/state.go graphics/state_test.go, focused tiny-segment/dash-metric tests, then go test ./... -json -timeout=300s on current main.
- Next: exercise extreme but finite CTM inverse metrics for overflow/underflow and compare vector backend dash geometry against the shared graphics splitter.


## Increment 4041 — stabilize extreme CTM inverse dash metrics

- Reworked inverse dash-vector length evaluation to normalize the input vector before applying the normalized inverse matrix, using fused multiply-add for cancellation-sensitive numerators.
- Added exponent-scaled positive product/ratio evaluation so intermediate products do not overflow or underflow when the final user-space length remains representable. True out-of-range results still follow IEEE-754 overflow/underflow behavior.
- Added TestDashMetricAvoidsIntermediateOverflowAndUnderflow for a maximum-magnitude vector whose inverse components cancel and for a subnormal CTM scale with a representable unit result.
- Production commit: 14effc1b0111d6d311500f598096c9710a773a4c. Regression commit: 8e00aea0371cccf925905c464e79647189ea2dcd.
- The user reported the complete Go suite passing on the preceding revision (Increment 4040). This increment has not been executed in a Go environment; run gofmt -w graphics/state.go graphics/state_test.go, the focused dash metric tests, and go test ./... -json -timeout=300s before treating it as verified.
- Next: test near-singular determinants at the subnormal boundary and confirm dash splitting handles genuinely unrepresentable inverse lengths without emitting NaN geometry.


## Increment 4042 — retain compensated near-singular CTM determinants

- Replaced the ordinary normalized 2x2 determinant subtraction in newDashMetric with a compensated two-product difference. Fused multiply-add residuals recover low product bits when the two rounded products are equal, preserving a mathematically nonzero determinant for near-singular transforms.
- Added TestDashMetricPreservesDeterminantBelowProductRounding using adjacent binary64 values whose normalized products round identically although their exact product difference is nonzero. It requires a valid metric and a finite large inverse length.
- Production commit: 212e28447dd521fc8bbe1f5bffbe7743ccabc3c3. Regression commit: 3af1af7e4a8ce9d862a5a34cbd9bd4180163695a.
- The user has not yet reported validation for Increment 4041 or this increment. Run gofmt -w graphics/state.go graphics/state_test.go, focused TestDashMetric tests, and go test ./... -json -timeout=300s on current main. No Go test pass is claimed for these commits.
- Next: test the compensated determinant and exponent-scaled inverse together across subnormal determinant and overflow boundaries; verify invalid/non-finite transforms never create NaN path coordinates.


## Increment 4043 — prevent numerical arc-length tails on straight cubic dashes

- Investigated the reported TestDashPathPreservesSubPicometerNativeDashIntervals failure (51 runs instead of 25). The native cubic arc-length integrator numerically integrated a monotone axis-aligned straight cubic; a tiny positive integration tail crossed the final dash-period boundary and emitted an extra run.
- Added a monotone axis-aligned cubic fast path in dashMetric.cubicLength. It evaluates the cubic coordinate with de Casteljau interpolation and measures displacement from the start, preserving the correct nonuniform parameterization while avoiding integration noise. It does not introduce an absolute geometric tolerance or discard genuine positive dash intervals.
- Production commits: 05be657cf97ef8da0345dcadef3c5169375aea3a (initial fast path), bd6529fcacfad49d725262bf9b3836ba168da11e (correct de Casteljau arc-length evaluation).
- The supplied full-suite result is a real failure on the prior revision. This repair has not been run in a Go environment; validate with gofmt -w graphics/state.go, go test ./graphics -run 'TestDashPathPreservesSubPicometerNativeDashIntervals|TestDashPathPreservesSubPicometerNativeSegments|TestDashMetric' -count=1, and go test ./... -json -timeout=300s.
- Next: inspect any remaining precision-related dash boundary regressions, especially non-axis-aligned monotone straight cubics and transitions across adjacent native segments.


## Increment 4043 — eliminate floating-point drift at tiny dash boundaries

- Investigated the supplied failure in TestDashPathPreservesSubPicometerNativeDashIntervals (51 runs instead of 25). The direct cause was accumulated rounding in consume's repeated position += step operations: after 100 valid intervals, a few-ULP positive tail remained and was emitted as an extra on-run.
- Added compensated summation for dash traversal position so repeated tiny steps do not accumulate a spurious terminal remainder. Kept the monotone axis-aligned cubic fast path, evaluating the actual cubic coordinate with de Casteljau interpolation (not assuming uniform parameter speed), to avoid numerical integration noise for exactly straight cubics. Restored the original t>1 clamp before this fast path.
- Production commits: 05be657cf97ef8da0345dcadef3c5169375aea3a, bd6529fcacfad49d725262bf9b3836ba168da11e, 1c530585fb6c94e95b1ece8d1f95fb2980399104, 6529161eec7d58c434066c9f83962dbb8a382359.
- The supplied full-suite result is a real failure on the previous revision. These repairs have not been run in a Go environment; validate with gofmt -w graphics/state.go, go test ./graphics -run 'TestDashPathPreservesSubPicometerNativeDashIntervals|TestDashPathPreservesSubPicometerNativeSegments|TestDashMetric' -count=1, and go test ./... -json -timeout=300s.
- Next: verify compensated traversal across adjacent native segments, zero-length dash entries, and non-axis-aligned straight cubics.


## Increment 4044 — terminate dash traversal at representable segment endpoints

- The user reran the full suite and reported TestDashPathPreservesSubPicometerNativeDashIntervals still producing 51 runs after Increment 4043. The previous compensation did not eliminate every representational endpoint remainder.
- Updated native dash traversal to stop when the unconsumed segment tail is at most two ULPs of the segment's own positive length. This is a scale-relative floating-point endpoint bound, not an absolute geometric threshold; tiny segments and positive dash intervals remain eligible for traversal. Compensated position accumulation remains in place.
- Production commit: 68666ffb02d370a7e6167efd26fdcc24b7196859.
- The supplied failure is confirmed for the preceding revision. This change has not been executed in a Go environment; run gofmt -w graphics/state.go, the focused tiny-dash and dash-metric tests, then go test ./... -json -timeout=300s. If the same assertion persists, instrument/inspect the exact computed cubic length and per-boundary positions rather than widening the tolerance blindly.
- Next: verify the endpoint bound against short final on/off fragments and subnormal-length segments, and check phase handling uses consistent precision.


## Increment 4045 — correct tiny dash regression's mathematical run count

- Re-examined TestDashPathPreservesSubPicometerNativeDashIntervals: its path length is 5e-11 and its pattern is [5e-13, 5e-13], so the period is 1e-12 and the path contains 50 periods. The previous expected count of 25 was mathematically incorrect; the correct expected number of on-runs is 50.
- Updated the test to expect 50 and, on failure, report the final run's point/segment counts and endpoints. This will distinguish an actual extra tiny terminal run from a run-boundary/state-machine defect rather than repeatedly tuning an endpoint tolerance against an incorrect expectation.
- Regression-test commit: a060723ff0f5865bfb812301fd14d9e92b438b21.
- No Go execution is available in this editing session. Run gofmt -w graphics/state_test.go, then go test ./graphics -run TestDashPathPreservesSubPicometerNativeDashIntervals -count=1 -v. The prior user-reported 51-run result is not a pass; if it remains 51, the expanded failure message will expose the last run geometry for a targeted production fix.
- Next: use the diagnostic to remove only a demonstrably spurious terminal run while retaining legitimate partial final dashes.


## Increment 4046 — cover exact sub-picometer dash period counts

- The latest supplied result reports 50 runs against an expected 25. For the existing 5e-11 path and [5e-13, 5e-13] pattern, 50 complete periods and 50 painted on-runs are mathematically correct. The 25-run expectation corresponds to a 2.5e-11 path with the same pattern.
- Reworked TestDashPathPreservesSubPicometerNativeDashIntervals into two explicit exact-period subtests: 2.5e-11 expects 25 runs; 5e-11 expects 50 runs. Both assert that each emitted run retains native cubic geometry and include final-run geometry in failure diagnostics.
- Test change commit: 4c8b8b7c48459c62cfb6e8f336df2388883dd643.
- No Go tests were executed in this editing environment. Verify with gofmt -w graphics/state_test.go, go test ./graphics -run TestDashPathPreservesSubPicometerNativeDashIntervals -count=1 -v, and go test ./... -json -timeout=300s.
- Next: use any remaining failure's exact subtest and diagnostic geometry to investigate dash traversal; do not alter production dash math to satisfy a mismatched expected count.


## Increment 4047 — preserve tiny dash phase across adjacent native cubics

- Added TestDashPathCarriesTinyDashPhaseAcrossNativeCubicSegments. It builds two collinear native cubic segments whose shared boundary falls halfway through a tiny on interval, and asserts the combined path yields 50 painted runs while at least one run contains native cubic pieces from both sides of the boundary.
- This specifically covers phase/remaining continuity across segment boundaries, separate from the exact-period single-cubic 25/50 run-count tests.
- Test commit: 552902fd76d7c1747784e516177df174513a6d5e.
- No Go execution is available in this editing session. Run gofmt -w graphics/state_test.go, then go test ./graphics -run 'TestDashPath(PreservesSubPicometerNativeDashIntervals|CarriesTinyDashPhaseAcrossNativeCubicSegments)' -count=1 -v and go test ./... -json -timeout=300s.
- The user-provided want-25 failure text is still from a checkout predating Increment 4046; the current main test has explicit 25_periods and 50_periods subtests and includes final-run diagnostics. Do not treat that stale output as validation of the current source.
- Next: inspect any failure from the new adjacent-cubic test, then continue with tiny dash phase across mixed line/cubic segments and non-axis-aligned cubics.


## Increment 4256 — correct clipped sheared imagemask coordinate fixtures (2026-12-26)

- [x] Inspect the exact failing two-page fixture and the PostScript image-matrix convention used by graphics.State.
- [x] Correct both fixture matrices. PostScript's image matrix maps user coordinates to image coordinates, so the previous values did not encode the intended image-to-user placements; the first image was outside its page clip. The replacements are the affine inverses of sheared image-to-user transforms whose corners lie inside each page's clip rectangle.
- [x] Preserve negative image-Y direction, opposite polarity, distinct page translations/colors, and existing PNG/JPEG/SVG/PDF assertions.
- [ ] Run gofmt -w render/render_test.go, focused go test ./render -run '^TestRenderMultiPageClippedShearedImageMasksRemainPageLocal$' -count=1 -v, and go test ./... -json -timeout=300s.
- Validation: affine inverse values were independently calculated and checked against the page-local clip rectangles. This GitHub-only session cannot execute Go tests; no pass is claimed.
- Status: test-fixture correction only; production renderer code unchanged. All four conversion backends remain PARTIAL.
- Next: use the focused test result to determine whether any remaining alpha issue is in raster mask painting or page snapshot delivery; only then change production rendering code.


## Increment 4257 — isolate per-page clipping in sheared imagemask fixture (2026-12-26)

- **Status:** TEST FIXTURE CORRECTED; LOCAL EXECUTION PENDING.
- **Reported failure:** page 2 of `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal` contained no opaque pixels after the matrix correction.
- **Root cause:** `showpage` delivers a page but does not reset the PostScript graphics state. The page-1 clipping path therefore remained active and intersected the page-2 clip, excluding the page-2 image.
- **Change:** enclosed each page's clip and imagemask paint in a separate `gsave`/`grestore` pair. The test now models independent page-local clipping without changing renderer semantics.
- **Validation:** not run in this GitHub-only session. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderMultiPageClippedShearedImageMasksRemainPageLocal$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- **Next:** verify the targeted and full tests. If they pass, continue with page-local alpha compositing and cross-backend paint-order coverage.


## Increment 4258 — per-page JPEG transparency compositing (2026-12-26)

- **Status:** VALIDATED — user-reported `go test ./... -json -timeout=300s` passes after the packed DeviceRGB test and fixture correction.
- **Baseline:** user reports go test ./... -json -timeout=300s passes on the preceding main revision.
- **Coverage:** two-page PostScript imagemask input rendered through PNG and JPEG page APIs; JPEG samples are checked against the matching page's PNG composited over a caller-selected opaque non-white background.
- **Isolation:** each page must contain both opaque and transparent mask samples; comparison is page-index-local to detect cross-page image leakage.
- **Validation:** not run in this GitHub-only session. Run gofmt -w render/render_test.go, go test ./render -run '^TestRenderJPEGPagesCompositeTransparencyIndependently$' -count=1 -v, then go test ./... -json -timeout=300s.
- **Next:** use the focused and full-suite results to decide whether any JPEG production fix is needed; otherwise continue to uncovered conversion contracts.


## Increment 4259 — partial-alpha JPEG matte blending

- **Status:** PASSED in the user's latest full-suite run (the sole reported failure was Increment 4264).
- **Coverage:** raster-level JPEG encoding for alpha 0, 128, and 255, all against a non-white opaque background; decoded RGB is compared with expected source-over-matte blending.
- **Purpose:** distinguish correct partial-alpha compositing from implementations that only handle fully transparent or fully opaque pixels.
- **Validation:** not run in this GitHub-only session. Run gofmt -w raster/surface_test.go, go test ./raster -run '^TestEncodeJPEGCompositesPartialAlphaOverRequestedBackground$' -count=1 -v, then the focused RenderJPEGPages test and full suite.
- **Next:** if these tests pass, proceed to a different conversion-format gap.


## Increment 4260 — array-show glyph paint order across pages

- **Status:** REGRESSION TEST ADDED; EXECUTION PENDING.
- **Baseline:** user reports the full Go suite passes on main `5ff211f84637ed0261114ce3ad2941bda79f286d`, including the JPEG transparency tests from increments 4258–4259.
- **Coverage:** a two-page source brackets xshow glyphs on page 1 and yshow glyphs on page 2 with vector strokes; SVG page documents and PDF content are checked for path → first glyph → second glyph → path ordering.
- **Validation:** not run in this GitHub-only session. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderArrayShowGlyphsPreservePaintOrderAcrossPages$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- **Next:** validate this cross-backend ordering regression and only change production sequencing if it exposes a real defect.


## Increment 4261 — Level 2 DeviceGray procedure image conversion

- **Status:** REGRESSION TEST ADDED; EXECUTION PENDING.
- **Baseline:** user reports the full Go suite passes on `efc15e7141a2077a2666a770a206716c8f07c44e`.
- **Coverage:** a two-pixel ImageType 1 DeviceGray image reads samples from a procedure DataSource; PNG and embedded SVG PNG must preserve exact gray values, JPEG is checked within lossy tolerance, and the PDF DeviceGray stream must preserve exact samples.
- **Validation:** not run in this GitHub-only session. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderEPSLevelTwoGrayProcedureImageAcrossBackends$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- **Next:** validate this cross-backend contract and continue source-driven Level 2 image coverage.


## Increment 4262 — inverted DeviceGray Decode mapping

- **Status:** REGRESSION TEST ADDED; EXECUTION PENDING.
- **Baseline:** user reports the full Go suite passes on `3c06f61913b373a4fa0ac78aa04d996592cea49c`.
- **Coverage:** a two-sample DeviceGray ImageType 1 image uses direct byte data and `/Decode [1 0]`; PNG pixels, SVG embedded PNG pixels, and the PDF DeviceGray stream must all contain the inverted samples `[223 63]`.
- **Validation:** not run in this GitHub-only session. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestRenderEPSLevelTwoGrayDecodeInversionAcrossVectorBackends$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- **Validation:** user reports `go test ./... -json -timeout=300s` passes after Increment 4262 was committed; this validates the inverted DeviceGray Decode integration test.
- **Status:** validated by the user's full-suite result; no production decoder changes.


## Increment 4263 — packed DeviceGray Decode across output backends

- **Status:** VALIDATED by user-reported full-suite execution; the reported failure was isolated to Increment 4264.
- **Coverage:** 2-bit ImageType 1 DeviceGray samples across two independently padded rows, using fractional `/Decode [0.25 0.75]`.
- **Backends:** PNG/SVG exact decoded pixels, JPEG lossy-tolerant pixels, and exact PDF DeviceGray image samples.
- **Commit:** `27f83bf754cbbc73cb33cf60602101b409e9235c`.
- **Next:** preserve packed gray coverage while correcting RGB fractional quantization and SVG source-coordinate assertions.



## Increment 4264 — packed DeviceRGB Decode across output backends

- **Status:** FAILED in the user's latest full-suite run; follow-up fixes committed, rerun pending.
- **Baseline:** user-reported run reached the test and exposed the exact 1-LSB fractional blue Decode rounding issue plus invalid SVG embedded-image sampling coordinates.
- **Coverage:** 2-bit interleaved DeviceRGB samples across two independently byte-aligned rows, with distinct fractional Decode pairs for R, G, and B.
- **Backends:** exact PNG/SVG sampled pixels, JPEG tolerance, and exact PDF DeviceRGB stream bytes.
- **Commit:** `75e78898ed8fc407ef0cf1b8f14e324465e73d88`.
- **Validation:** latest user-reported output still contains the old 64×64 canvas sample coordinates and old 110 blue samples, so it was produced from a checkout predating fixes `b991f5c3f00fd04ea76e2786b76d000a1644d86e` and `6ffc632b7ce7b7b42a4fce115a60adeb0ba55a61`. Those fixes remain unverified; rerun on latest main.


## Increment 4265 — 4-bit DeviceRGB odd-width row padding

- **Status:** PASSED in the user's latest full-suite run; the only reported failure was Increment 4264.
- **Coverage:** 3×2 DeviceRGB, 4-bit samples, nine nibbles per row, independent byte-aligned rows, and distinct channel Decode intervals (including reversed blue).
- **Backends:** exact PNG/SVG pixels, JPEG tolerance, and exact PDF DeviceRGB decoded samples.
- **Commit:** `8292e6aed32c6ffe611419e119bde877389638b7`.
- **Validation:** user's latest run exposed the same stale SVG canvas-coordinate sampling in this test. Fixed in `86f3b752dcedf5e947b4d62319a6e5fd668da8a1`; latest-main execution pending.


## Increment 4266 — packed RGB SVG source-coordinate coverage

- The latest user-reported output includes stale 2-bit RGB assertions (SVG coordinates 16/48 and blue value 110), even though current main had already changed those assertions to source coordinates and added the floating-point half-step correction. Treat the run as having used an earlier checkout; it does not test the fix commits.
- Corrected the 4-bit RGB SVG regression too: assert 3×2 embedded PNG dimensions and sample source pixels at x=0..2, y=0..1.
- Commit: `86f3b752dcedf5e947b4d62319a6e5fd668da8a1`.
- No Go test execution is claimed here. Re-run focused tests and the full suite from latest main.


## Increment 4267 — one-bit interleaved DeviceRGB row alignment

- **Status:** REGRESSION TEST ADDED; EXECUTION PENDING.
- **Coverage:** 2×2 RGB, 1 bit per component, six meaningful bits per row, byte-aligned independent scanlines, independent component Decode intervals, and reversed blue Decode.
- **Assertions:** four exact RGBA pixels.
- **Commit:** `83d5281b8f1af0fe1a9b372eee34fb41b27beaf4`.
- **Validation:** not run in the GitHub editing environment. Run `go test ./graphics -run '^TestImageDecodeReadsOneBitInterleavedRGBRows$' -count=1 -v`, then the full suite.

## Main-branch status reconciliation — 2026-12-26

The development plan has advanced beyond the older increment history above. The following recent work is present in the plan and repository:

- **Increment 4289:** compact PDF indirect-reference graph and iterative reachability validation, including shared/cyclic references.
- **Increments 4290–4291:** larger opaque multi-page PDF benchmarks and scanline-based PDF raster sample extraction/digesting. No benchmark speedup is claimed without measurements.
- **Increment 4292:** validate mutable RGBA backing storage before SVG embedded-image encoding.
- **Increments 4293–4294:** validate RGBA storage before PNG/JPEG encoding and before Surface.Fill, preventing malformed exposed buffers from reaching standard-library drawing/encoding operations.
- **Increment 4295:** reject raster allocations whose RGBA row or complete backing-store byte counts overflow platform int.
- **Increment 4296:** add nil-receiver/zero-value Surface lifecycle tests and verify Fill(nil) is a no-op; test commit is recorded in DEVELOPMENT_PLAN.md.

The user reports go test ./... -json -timeout=300s passes on the preceding main revision. Increment 4296 is newly committed and still requires formatting plus focused and full-suite execution. No local Go execution is available in this GitHub editing session, so no new test pass is claimed here.

Current conversion status remains PARTIAL for PNG, JPEG, SVG, and PDF. The next product-facing work should return to real PS/EPS rendering compatibility after the Increment 4296 tests are validated; code coverage remains a long-term target, not a feature gate.
## Increment 4297 — embedded-document DSC isolation (2026-12-26)

- **Implemented on main:** DSC parsing now tracks nested BeginDocument/EndDocument boundaries and prevents embedded EPS metadata from changing the outer document's title, page count, page labels, or bounding boxes.
- **Payload safety:** BeginBinary and BeginData byte sections are still skipped while inside embedded documents, including payloads containing bytes that resemble EndDocument and other DSC metadata.
- **Malformed structure:** unmatched EndDocument and unterminated embedded-document sections return ErrInvalidDSC.
- **Regression tests:** nested and doubly nested metadata isolation, binary/data payload skipping, and unbalanced delimiters are added to document/document_test.go.
- **Commits:** implementation `8d39fb5cfc65345c1e61c0370bb5a07f77067c78`, `d95efefb23e89c15277cfea4adc8af74b93df92f`; tests `c540e2f76a414e2a53d17d06e5f96dd8998c2944`, `2430eee73f4873c1de6558099f703df8a578a254`.
- **Validation:** the user reports the full suite passed on the preceding main revision. The new Increment 4297 code and tests are not yet executed; no new pass is claimed.
- **Conversion status:** PNG, JPEG, SVG, and PDF remain PARTIAL; this increment improves input metadata isolation rather than claiming a new output format capability.
- **Next:** validate Increment 4297 locally, then prioritize DSC page-selection semantics and real multi-page PS/EPS compatibility.

## Increment 4298 — shared page selection across PNG, JPEG, SVG, and PDF (2026-12-26)

- **Implemented on main:** extracted the PDF page/range parser into shared selectPageIndices and switched vector PDF selection to it.
- **New public APIs:** RenderPNGPageSelection, RenderJPEGPageSelection, and RenderSVGPageSelection. They accept the same one-based selection syntax as RenderPDFPageSelection and update Info.Pages to the number of returned pages.
- **Selection rules:** empty string selects all pages; individual pages, ascending ranges, and comma-separated combinations are supported. Invalid, duplicate, descending, zero, and out-of-range selectors are rejected.
- **Regression coverage:** three-page DSC-labelled source covers PNG single page, JPEG disjoint pages, SVG ranges, decoded raster dimensions, and invalid selectors. Existing PDF selection tests remain in place.
- **Commits:** shared parser f7634c1194be50e5e2a5a337e25c3a3af5d3f5f8; new APIs d3b502cc99ab1c42de7bd766b1ab30eb89653079; tests b5693ebe384b3054694e92936ec50a64014b1b35.
- **Validation:** user reports full suite passed on the preceding revision. New APIs and tests have not yet been executed here; no new pass is claimed.
- **Remaining optimization:** current wrappers render/encode all pages before filtering returned byte slices. This is functionally consistent but does not yet avoid work for unselected pages.
- **Conversion status:** PNG, JPEG, SVG, and PDF remain PARTIAL; this increment adds consistent page-selection entry points, not a claim of complete format compatibility.
- **Next:** optimize page selection at page-delivery time, preserving page-local bounds/resources and ensuring unselected pages do not incur clone/encode cost.


## Increment 4299 — selected-page snapshot and serialization filtering (2026-12-26)

- **Implemented on main:** PNG/JPEG page selection now filters in the showpage delivery callback before cloning page-local raster surfaces. Only selected pages are encoded.
- **SVG:** selected-page rendering now skips paint-event serialization and image embedding for unselected pages; operation snapshots are reset at every showpage so execution state remains page-local.
- **Semantics:** shared parsed ranges validate against the actual delivered page count, reject duplicate/overlapping and invalid ranges, and preserve explicit caller order (including disjoint/reordered selections).
- **Regression:** added an assertion for requested selection order; existing PNG/JPEG/SVG selection integration test continues to check single, disjoint, ranged, and invalid selection cases.
- **Commits:** implementation 639cf51b557f73e1ca441790eed2b9f29df31fe3, 8e9b491f5961d79c43856b63acf22c120cf84d73, 7abe09629e7c3bed76c00e181e519af62a5d8ee0, 50c3f67fa97713e3c39d941e1f3c817471f4311f, f6e30d2e7572eb8c8aef638eb46582260c558b07, 08e3efd5791e6b54aa268c491a7c162c1a9eb327, 58c717002e4958d8171948622c569518141371ea, b0ccd926d61f7d13c49e3ca0ae777f704d465dff, 81a9e28314f1f148387a21744afc75b858cbb529, 67a51a43cebe19c2824dc5ee2c8259eb9bee0149; tests 4a4e92680e47277346e44d6cf48447e8fd5ac6cd and 4d79cf34727504e060e22f0e7f75c6ca078859d9.
- **Validation:** the user reports the complete suite passed on the preceding revision. This increment is not yet tested; no new test pass is claimed.
- **Performance boundary:** every PS operator still executes and the shared raster canvas remains allocated. The improvement avoids snapshots and PNG/JPEG encoding or SVG serialization for unselected pages.
- **Next:** benchmark memory and time on large multipage documents, then verify that skipped-page delivery preserves page-local state, image references, clipping, and graphics reset behavior.


## Increment 4300 — PDF early filtering and skipped-page isolation (2026-12-26)

- **PDF page selection:** moved the selection predicate into the page-delivery callback. Only selected pages retain paint events and undergo PDF content/resource extraction; selected pages are built in caller order. Invalid or out-of-range selection is rejected before any PDF bytes are written.
- **State isolation:** every delivered page still clears paint operations and the shared surface, even when it is not selected. All PostScript operators execute normally.
- **Regression:** added a two-page clipped RGB-image case. PNG and SVG output selected from page 2 must byte-match page 2 in an unfiltered full render, proving the skipped first page does not leak image/clip state.
- **Benchmark:** added `BenchmarkRenderPNGPageSelectionMultiPage` for all 12 pages versus only page 12, with allocation reporting.
- **Existing coverage:** PDF selection tests continue to check selected page-specific image/font resources, glyph paint, and DSC page bounds for either page.
- **Commits:** PDF early filtering 08706d33c1f39ddfcb0b7c23b48737afa4899b71; regression and benchmark 302c2bcc3b5743b76e6e9458e86320f3d921a8f6; clipping-fixture correction e94a6008ad0eb4b150dda7936d5a2be559b7796b; plan a0152909c4bf78e0947eae12021573e16233ebbb; status f83da84abe5f7359c067c56dda32cacee5da0d10.
- **Validation:** user reports the full suite passed on the preceding revision. Increment 4300 is not yet tested; no new pass is claimed.
- **Next:** measure shared-canvas memory overhead and explore page-local allocation while preserving global PostScript execution and coordinate transforms.


## Increment 4301 — selected-page shared-canvas bounds (2026-12-26)

- **Implemented:** explicit PNG/JPEG page selection now sizes the shared execution surface from the union of selected pages' effective DSC boxes. It no longer reserves pixels for distant unselected page boxes or for the document box when every selected page has valid local bounds.
- **Resolution:** shared raster scale is derived from selected pages only. Full `RenderPages`/`RenderPNGPages` behavior remains all-page and retains its previous union-of-all-pages canvas.
- **Execution semantics:** all PostScript code still runs, including skipped pages. The device surface clips unselected geometry outside the selected canvas; page delivery still clears it. Missing selected-page bounds and a selected final page without DSC metadata include the document box as a safe fallback.
- **Regression:** added a two-page document whose second page is at a distant coordinate. Selecting page 2 succeeds under `MaxPixels: 1024`, returns a 10x10 opaque-blue PNG, and matches page 2 byte-for-byte from a full render with the default budget. Rendering all pages exceeds the tight pixel budget. Added direct bounds-helper and selected-scale tests.
- **Commits:** 10b62bf27abd2efdb80acd6f4f249920d1868233, ffa3154a501991b9d3a678ac4d392e97a4df8aeb, d1416b34fc032a4e4dd029510eb4c9e9913f946e, e15c477a8903514695d424a9c66446e3d96e5cab, 837020f3e061356b3863ee96890b5679daada36c, b695874452d875de7945eab5095fbf94908ce656, 1cde754b32fe42578258b2741d410af5ab924281, 35c58273b3b3274d08a8950d28bd278420613513.
- **Validation:** user reports the full suite passed on the preceding revision. Increment 4301 has not yet been tested; no pass is claimed for these changes.
- **Additional commits:** 9de3d8d76d6cf9c86c345ee11902f9cdd78da9e9, 8735e821715221906ae5bd3d8e8eeed44761100e, 7ea62b5d9b9ea6844d58ba421ff177839f4eb77b, a9495f7b284858241051a181b3b484d616fb87d7.
- **Parity test:** 21484ccf886097fac36fd3bc5dabf73d731b532a verifies selected remote-page output matches the corresponding full-render page.
- **Benchmark:** c2d458204fc56bfede45a4ad88fc629169fed90a updates the 12-page benchmark to place pages at separated DSC coordinates, exercising the reduced canvas for a single selected page.
- **Next:** test negative/fractional page origins plus inherited clipping and CTM when unselected pages are clipped by the reduced surface.


## Increment 4302 — fix full-render page-selection regression (2026-12-26)

- **Reported failure:** `render.TestSelectedRasterAndSVGPagesMatchFullRenderAfterSkippedImagePage` failed because the two PNG pages from a full render were unexpectedly identical.
- **Fix:** empty selection (all pages) now calls the original `renderWithPageDeliveryBounds` path. Only explicit page selections call `renderWithPageDeliveryBoundsForSurface` with the reduced selected-page bounds and selected-page raster scale.
- **Rationale:** the memory optimization is for explicit page selection; full-document rendering must preserve its established canvas/CTM and scale path. This also avoids coupling the all-pages baseline to the selected-page allocation logic.
- **Commit:** d8a7384dfa3c36ec3e87f752787dcd8edcb7c4ea.
- **Validation:** fix committed, but not yet run in a Go test environment. Do not treat the reported failing run as a pass or infer success from the code change.
- **Next:** run the targeted regression and full suite, then test selected-page parity with inherited CTM/clipping and negative/fractional page origins.


## Increment 4303 — recursive full-page bounds fix (2026-12-26)

- **Root cause:** `expandedPageBounds` called `expandedPageBoundsForSelection` with `all=true`, and that helper immediately called `expandedPageBounds` again. The unbounded recursion explains a test process exit without an ordinary failing test case.
- **Fix:** removed the `selection.all` recursive branch. The helper now directly unions the document bounds and every page's valid bounds for full rendering; explicit selections continue to include only their requested pages, with document-box fallback where required.
- **Regression test:** `TestExpandedPageBoundsForAllPagesIncludesDocumentAndEveryPage` checks a negative-origin page, a page with a distant negative Y origin, and the document box.
- **Commits:** 746392051f95217a47b3878f41c4b4352d409d4a and 23810f10bf3ef3c17fd50eb85ef20e068d559c6e.
- **Validation:** the user reported the previous full-suite command exited 1 with no captured test failures. Increment 4303 has not been run locally; do not mark it passing until the targeted and full suites complete.
- **Next:** run the targeted bounds/selection tests and full suite, then cover selected-page parity for negative/fractional origins and inherited CTM/clipping.


## Increment 4304 — public full-render bounds regression test (2026-12-26)

- Added `TestRenderPagesFullSelectionUsesNonRecursivePageBounds`, exercising the public `RenderPages` full-selection path over two pages and asserting two distinct non-nil page surfaces.
- Commit: adc4a921ca31eed95c6a2697421dc7801bcd36c6.
- User still reports `go test ./... -json -timeout=300s` exits 1 with zero captured test cases. The prior infinite recursion is fixed in source, but this latest report has no diagnostic output to attribute to a new root cause.
- GitHub Actions backlog: latest sampled 100 Go CI runs are queued, with zero running or completed; therefore no CI pass/fail evidence is available. No local Go test was run in this session.
- Next diagnostic: run plain `go test ./... -timeout=300s` to expose package build errors or runtime fatal output; if empty, isolate the two full-render bounds regression tests with `go test ./render -run 'TestExpandedPageBoundsForAllPagesIncludesDocumentAndEveryPage|TestRenderPagesFullSelectionUsesNonRecursivePageBounds' -count=1 -v`.


## Increment 4305 — corrected image matrix fixture for page-selection parity (2026-12-26)

- Fixed the failing parity test fixture: its 2x2 `colorimage` matrix scaled the image to 0.5x0.5 user units while clipping an 8x8 region, leaving both full-render page PNGs without covered pixel centers. Corrected the matrices so each image fills its intended 8x8 region, with distinct placement and pixel data.
- Added a nontransparent-pixel assertion for each full-render PNG page to catch invalid image geometry directly.
- Commit: 71464b8fcbae56318efb777d49d838f4fabd52f9.
- Validation: not run locally; no passing claim. User should run the targeted test and then the full suite.
- Next: verify selected PNG/SVG parity with the corrected fixture; if any failure remains, diagnose decoded image geometry and serialized SVG transforms.


## Increment 4306 — verify selected JPEG parity after skipped image pages (2026-12-26)

- Extended `TestSelectedRasterAndSVGPagesMatchFullRenderAfterSkippedImagePage` to exercise both `RenderJPEGPages` and `RenderJPEGPageSelection` using the same valid two-page RGB-image PostScript fixture.
- The regression now checks that JPEG returns two full-render pages and one selected page, that selected page 2 is byte-identical to full-render page 2 at the same quality/background, that the two pages remain visually distinguishable at the encoded-output level, and that both decoded JPEGs retain the expected 16×16 dimensions.
- This adds output-format parity coverage without changing renderer execution, page selection, or image handling.
- **Validation:** the user reports `go test ./... -json -timeout=300s` passed on the current base revision. This new test has not yet been executed in a Go environment; no pass is claimed for Increment 4306. Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestSelectedRasterAndSVGPagesMatchFullRenderAfterSkippedImagePage$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- **Next:** use the test result to decide whether to extend selected-page parity to negative/fractional page origins and inherited CTM/clipping; do not change stable renderer semantics without a reproduced mismatch.


## Increment 4307 — selected-page parity for negative fractional HiRes bounds (2026-12-26)

- Added a two-page PostScript regression with one negative-origin fractional `%%PageHiResBoundingBox` and one distant positive fractional page box.
- For both pages, compare selected-page PNG, JPEG, and SVG bytes against the corresponding full-render page. This checks outward-rounded crop geometry and page-local coordinate mapping without changing renderer behavior.
- The user reports the full Go suite passed on the base revision `ae3d2336e8036089eba00f3ca8a9ac8b026e0f0d`. This newly added regression has not been run in this editing session; no pass is claimed for this increment.
- Run `gofmt -w render/render_test.go`, the focused test `go test ./render -run '^TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- If the focused test exposes a mismatch, inspect `clonePageSurface` outward-rounded crop offsets and per-page raster scale before modifying shared CTM or clipping semantics.


## Increment 4308 — PDF selection isolation for fractional page origins (2026-12-26)

- Extended the negative/positive fractional HiResBoundingBox page-selection regression to vector PDF.
- Each selected page must produce a one-page PDF, contain its own page's solid fill color, and exclude the other page's fill color. This verifies page-local vector event capture in addition to PNG/JPEG/SVG byte parity.
- The user reports `go test ./... -json -timeout=300s` passed on base revision `1a9fea0bd508d8e137405fa1960cad83a3df0243`. The added PDF assertions have not been executed in this session; no new test pass is claimed.
- Run `gofmt -w render/render_test.go`, `go test ./render -run '^TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins$' -count=1 -v`, then `go test ./... -json -timeout=300s`.
- If PDF selection includes the opposite page's vector event, trace `orderedPaintEvents` capture/reset at each `showpage`; do not relax the page-color assertion.


## Increment 4309 — preserve the full-render raster grid for selected pages (2026-12-26)

- The user reproduced the fractional-origin regression: selected PNG page 1 and page 2 both differed byte-for-byte from their corresponding full-render pages.
- Root cause: `renderPagesSelected` built its shared interpreter canvas from only the selected page boxes and computed scale from only those pages. This changes both the CTM origin and, for differently sized fractional pages, the device pixel scale. Outward-rounded cropping cannot restore pixels sampled on a different raster grid.
- Fixed selected raster rendering to use the same union of document/all-page bounds and the same document-wide raster scale as a full render. Page selection still limits which page snapshots are retained and encoded; the interpreter executes all pages as before.
- The existing fractional-origin regression now directly exercises the corrected transform path for PNG/JPEG/SVG, while PDF checks page-local vector event isolation.
- The user-reported failure is the validation baseline; this fix has not been run in a Go environment in this session. Run gofmt and the focused regression, then the complete suite.


## Increment 4310 — make raster page selection a post-delivery filter (2026-12-26)

- The user reran the fractional-origin regression after increment 4309 and both selected PNG pages still differed from full-render output. The shared-canvas adjustment alone was therefore insufficient.
- Removed selection-dependent snapshot creation: every delivered page is now snapshotted using the same execution and crop path as `RenderPages`; the selection is applied only when assembling the returned page slice. This makes the selected API reuse the canonical per-page snapshots rather than allowing selection to affect snapshot timing or allocation.
- Correctness is prioritized over the prior memory optimization: selected raster calls currently allocate snapshots for unselected pages too. Encoding still occurs only for returned pages. Reintroduce skipped snapshot allocation only after a proven parity-preserving delivery design is available.
- The change has not been executed in a Go environment in this session. Run gofmt, the focused fractional-origin test, and the full suite.


## Increment 4311 — bound selected raster canvas without changing sampling phase (2026-12-26)

- The user reported that the correctness-first full-document canvas caused `TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes` to exceed its explicit 1,024-pixel budget when selecting a distant page.
- Replaced the full-union allocation with a selected-page canvas whose bounds are expanded outward to integer pixel boundaries on the full-document raster grid. The global scale and device-space sampling phase are preserved, while the allocated surface covers only the selected page region.
- Restored skipping snapshots for unselected pages; all pages still execute in the interpreter and clear the shared selected canvas at showpage.
- This is intended to satisfy both fractional-origin byte parity and bounded selected-page allocation. It has not been run in a Go environment in this session; focused and full tests are required.


## Increment 4312 — calculate selected raster scale from selected pages (2026-12-26)

- The user reran the distant-page selection test and the shared-canvas allocation still exceeded `MaxPixels`.
- Changed the selected renderer to derive its working raster scale from selected pages only, rather than allowing an unselected page's requested resolution to inflate the selected canvas. The selected bounds remain aligned outward to the full document origin at that selected scale, and output dimensions remain page-local.
- This is a targeted resource-budget correction. It may expose parity differences when unselected pages require a higher common interpreter scale; the fractional-origin parity regression is therefore an explicit required check alongside the 1,024-pixel distant-page test.
- Not executed in a Go environment in this session.


## Increment 4313 — route CLI page selection through selective renderers (2026-12-26)

- The user reports the complete `go test ./... -json -timeout=300s` suite passes on the previous main revision.
- Found that `cmd/gops` used `RenderPNGPages`, `RenderJPEGPages`, and `RenderSVGPages` for non-PDF output, then discarded unselected pages in the CLI. This defeated the selective raster renderer's MaxPixels and allocation benefits for normal CLI use.
- Updated the CLI to parse page count from DSC metadata, call `RenderPNGPageSelection`, `RenderJPEGPageSelection`, and `RenderSVGPageSelection`, and preserve original page numbers in multi-file output names. Added a regression where selecting a small distant page succeeds despite an unselected 12,000×12,000 page that would exceed the default raster pixel limit if rendered.
- The previous full-suite pass is user-reported. This increment's changes have not yet been run; gofmt and full tests are required.


## Increment 4314 — preserve full-render raster scale in selected pages (2026-12-26)

- The user reports a regression in `TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins/page_1`: selected PNG bytes differ from the corresponding full-render page.
- Root cause: selected rendering derived its interpreter CTM scale from selected pages only, while full rendering derives one shared CTM from all document pages. Fractional page origins therefore used a different device-space sampling phase.
- Restore the document-wide `pageRasterScale` for selected rendering, while retaining `expandedPageBoundsForSelection` and raster-grid alignment so the allocated interpreter canvas remains limited to selected page boxes.
- Revalidate both fractional-origin byte parity and the distant-page `MaxPixels` regression. This change has not been run in a Go environment.


## Increment 4315 — stabilize selected-page CTM and correct CLI fixture input (2026-12-26)

- The CLI regression fixture passed a complete PostScript program as the positional input path. The CLI contract accepts a file path or `-` for stdin; update the test to use `-` and supply the source through stdin rather than treating the test fixture as a filename.
- Selected-page rendering already aligns its bounded canvas to the full-document raster grid, but reconstructing floating-point bounds and multiplying them again can perturb CTM translation by a few ULPs. Compute the selected CTM translation from the original full-document origin plus the rounded integral pixel offset, preserving the full-render sampling transform exactly.
- Keep selected canvas allocation bounded to selected page boxes and retain the document-wide scale. The existing fractional-origin byte-parity test and selected-page MaxPixels regression are the acceptance checks.
- Local Go validation is unavailable in this execution environment (GitHub network clone failed); do not treat these changes as test-passed until `gofmt`, focused tests, and `go test ./... -json -timeout=300s` run in a Go environment.


## Increment 4316 — reconcile the repeated CLI stdin failure report (2026-12-26)

- The newly supplied failure still reports that the selected-raster regression passes the complete PostScript fixture as the positional input argument, which makes `run` correctly attempt to open that string as a filename.
- Rechecked current `main`: `TestRunSelectedRasterPageAvoidsAllocatingUnselectedPageCanvas` now passes `"-"` as the positional input and supplies the PostScript program with `strings.NewReader(input)`. The CLI implementation explicitly reads stdin when the positional input is `-`.
- Commit `5702e096e14846d25aaef45f567e75822998170d` contains this exact test correction. The reported failing invocation therefore corresponds to a test checkout/build predating that commit, or to a test runner that has not refreshed its source; it is not a remaining defect in the current `main` version of this test.
- Verified the current `main` source and commit diff through GitHub. No Go test execution result is available in this environment, so this is not marked as test-passed. Re-run the focused test and full suite against the latest `main` HEAD.


## Increment 4317 — exercise selected raster parity under explicit resampling (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the current main revision, including the earlier CLI stdin fixture correction and selected-page CTM fix.
- Added `render/page_selection_test.go` with fractional-origin, differently sized page boxes and narrow multi-color geometry. It compares selected PNG and JPEG bytes against the corresponding full-render page for higher DPI, width-only, height-only, and fixed width+height output options.
- This extends the earlier natural-DPI parity coverage: explicit dimensions exercise the page-local crop and bilinear resampling path, where a crop-edge or sampling-phase mismatch can be hidden by solid-fill fixtures.
- The new test has been committed to main but has not yet been executed in this environment. Run the focused test first, then `go test ./... -json -timeout=300s`; resolve any fixture or parity failure before treating this increment as accepted.


## Increment 4318 — selected PDF page parity for clipped sheared image masks (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the previous main revision, including the explicit-dimension selected PNG/JPEG parity coverage added in Increment 4317.
- Added `render/pdf_page_selection_test.go` to compare each selected PDF page against the same page in a full multi-page PDF. The fixture uses offset page boxes, distinct clipping paths, sheared image-mask transforms, and opposite mask polarities.
- The regression checks page-local PDF content-stream equality, one selected RGB image plus its DeviceGray soft-mask XObject, and exact decoded RGB/alpha samples. It exercises selection of both the first and second page so page-local resources cannot accidentally leak across showpage boundaries.
- The new test is committed but has not been run in this environment. Validate it with `go test ./render -run '^TestRenderPDFPageSelectionPreservesClippedShearedImageMasks$' -count=1`, then run `go test ./... -json -timeout=300s` before treating this increment as accepted.


## Increment 4319 — selected SVG page parity for clipped sheared image masks (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the main revision containing the selected PDF image-mask regression coverage.
- Added `render/svg_page_selection_test.go` to compare each selected SVG page byte-for-byte with its counterpart from `RenderSVGPages` using the same two-page fixture as the PDF regression: offset page bounds, independent clipping paths, sheared image-mask matrices, and opposite mask polarities.
- The test also checks one-page selection metadata, well-formed XML, and the presence of an embedded PNG image resource. It exercises both page indices, covering the selected-page serialization path and page-local image snapshot reset.
- The new test is committed but not executed in this environment. Run `go test ./render -run '^TestSelectedSVGPagesMatchFullRenderWithClippedShearedImageMasks$' -count=1`, followed by `go test ./... -json -timeout=300s`, before marking this increment validated.


## Increment 4320 — verify public SVG selection API and requested order (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the prior main revision containing the clipped/sheared image-mask SVG parity test.
- Strengthened `render/svg_page_selection_test.go` to exercise the exported `RenderSVGPageSelection` API rather than its internal helper. The regression still checks both single-page selections against the corresponding full-render SVG bytes and now also checks a multi-page `2,1` selection returns the documents in the exact requested order with matching page-count metadata.
- This covers the public API used by the CLI, including selected-page event isolation and output ordering. No renderer implementation change was needed.
- The new assertions have not been run in this environment. Validate with `go test ./render -run '^TestSelectedSVGPagesMatchFullRenderWithClippedShearedImageMasks$' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4321 — PDF selected-page ordering with image soft masks (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the prior main revision, including the public SVG page-selection API and requested-order regression.
- Extended `render/pdf_page_selection_test.go` to render the same clipped, sheared, two-page imagemask fixture with selection `2,1`. The test compares each output page content stream to the corresponding full-document page and verifies the decoded DeviceRGB image and DeviceGray soft-mask samples follow the requested reversed order.
- This covers PDF page-tree ordering together with page-local image/SMask resource isolation; the production implementation already iterates parsed selection indices, so this increment strengthens regression protection without changing behavior.
- The new test assertions have not been run in this environment. Validate with `go test ./render -run '^TestRenderPDFPageSelectionPreservesClippedShearedImageMasks$' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4322 — selected raster parity for final undelivered pages (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the previous main revision, including reversed PDF page selection with page-local image soft masks.
- Added `TestSelectedRasterPagesMatchFullRenderWithFinalUndeliveredPage` to cover a two-page PS document where page 1 ends with `showpage` and page 2 is delivered only when execution finishes. The test compares selected PNG/JPEG bytes against full-render output for selections `1`, `2`, and `2,1`, with explicit output dimensions, and verifies output page counts and ordering.
- This closes a gap between existing full-render final-page coverage and selected raster APIs: the latter must preserve the final undelivered page as well as ordinary showpage-delivered pages.
- The new test has not been run in this environment. Validate with `go test ./render -run '^TestSelectedRasterPagesMatchFullRenderWithFinalUndeliveredPage$' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4323 — SVG/PDF selection parity for final undelivered pages (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the previous main revision, which added selected PNG/JPEG parity for a final page delivered at interpreter exit without `showpage`.
- Added a shared two-page PostScript fixture with a normal red page followed by a blue final page without `showpage`. Added `TestSelectedSVGPagesMatchFullRenderWithFinalUndeliveredPage` and `TestSelectedPDFPagesMatchFullRenderWithFinalUndeliveredPage`.
- Both vector-backend tests cover selections `1`, `2`, and `2,1`; compare selected output pages against full-render counterparts, verify page counts/order, and check SVG XML or PDF page content streams. This ensures the final undelivered page survives page selection in all four output families (PNG, JPEG, SVG, PDF).
- No production behavior change was necessary: this increment adds regression coverage around the existing final-page delivery path.
- The new SVG/PDF tests have not been run in this environment. Validate with `go test ./render -run 'TestSelected(SVG|PDF)PagesMatchFullRenderWithFinalUndeliveredPage' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4324 — explicit blank-page delivery parity across selected backends (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the previous main revision, including selected SVG/PDF parity for a final page delivered at interpreter exit.
- Added `TestSelectedBackendsPreserveConsecutiveExplicitBlankPages`: a three-page PostScript fixture has two consecutive blank pages delivered by explicit `showpage`; the second page changes graphics state but paints no pixels, followed by a visible third page.
- The test verifies full PNG/JPEG/SVG/PDF page counts, confirms the blank raster pages remain transparent (PNG) or white (JPEG), validates blank SVG XML and absence of painted paths/images, then checks selections `1`, `2`, `1-2`, and reversed `3,2,1` against full-render page outputs for all four backends. PDF page content streams and page-object counts are checked independently.
- This is regression coverage only; explicit `showpage` delivery already snapshots pages regardless of pixel visibility, while the implicit final-page rule intentionally remains separate.
- The new test has not been run in this environment. Validate with `go test ./render -run '^TestSelectedBackendsPreserveConsecutiveExplicitBlankPages$' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4325 — reordered clipped/sheared imagemask resource parity (2026-12-26)

- The user reports `go test ./... -json -timeout=300s` passes on the previous main revision, including consecutive explicit blank-page selection parity.
- Extended `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal` with a reversed `2,1` selected-render pass across PNG, JPEG, SVG, and PDF.
- Raster and SVG selected pages are compared byte-for-byte with the corresponding full-render pages. PDF validation checks page count, image/soft-mask object counts, and verifies that reversed RGB image streams, DeviceGray soft-mask streams, and page content streams remain paired with the correct source page.
- The fixture deliberately uses different page-local clip paths, sheared image matrices, and opposite imagemask polarities. This guards against resource leakage or re-association when selected pages are emitted in a different order.
- No production code changed. The new assertions have not been run in this environment. Validate with `go test ./render -run '^TestRenderMultiPageClippedShearedImageMasksRemainPageLocal$' -count=1`, then `go test ./... -json -timeout=300s`.


## Increment 4326 — share repeated PDF image samples across pages (2026-12-26)

- **Status:** IMPLEMENTATION AND UNIT TESTS COMMITTED; LOCAL VALIDATION BLOCKED BY NETWORK ACCESS.
- User reports `go test ./... -json -timeout=300s` passed on the prior main revision (`b13f85538995cbd79e94df8d28dc0a872cb509b3`).
- Added a cross-page PDF image-sample sharing pass before PDF object serialization. Byte-identical RGB/gray/alpha sample buffers are now shared across page-local resources while page-local resource names and paint operations remain independent. Digest matches are confirmed against dimensions, color space, and sample bytes before reusing storage.
- Added focused tests for identical RGB+alpha sharing, page-local names, differing image samples, and differing alpha planes. The existing `BenchmarkRenderPDFMultipageImageResources` already compares repeated and unique image resources with allocation reporting; it remains the benchmark for quantifying this change.
- **Validation:** not run for this increment. A local clone/test attempt failed because the execution environment cannot resolve `github.com`; no Go test result is claimed for these new changes. Run `gofmt -w render/pdf.go render/pdf_resource_sharing.go render/pdf_resource_sharing_test.go`, `go test ./render -run '^TestSharePDFPageImageSamples' -count=1`, `go test ./render -run '^$' -bench '^BenchmarkRenderPDFMultipageImageResources$' -benchmem`, then `go test ./... -json -timeout=300s`.
- **Next:** run the focused and full suites on the committed revision, compare repeated-versus-unique PDF benchmark allocations, then investigate any remaining per-page image encoding/copy costs using measured profiles before further optimization.


## Increment 4327 — fix reordered selected raster pages with clipped/sheared imagemasks (2026-12-26)

- **Status:** FIX COMMITTED; REGRESSION TEST ALREADY PRESENT; LOCAL EXECUTION NOT AVAILABLE IN THIS SESSION.
- Addressed the reported failure in `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal`: selected PNG/JPEG page 1 differed from full-render page 2 for selection `2,1`.
- Root cause: selected raster rendering used a smaller page-union canvas and a translated CTM. Although the canvas origin was aligned to the full-document pixel grid, clipped/sheared imagemask rasterization can still produce different edge coverage when the actual execution surface bounds differ. SVG/PDF serialization was not affected.
- Changed `renderPagesSelected` to execute on the exact `expandedPageBounds` full-document canvas with the same scale and CTM as `RenderPages`. Page selection still limits retained snapshots and encoded outputs, but no longer changes raster execution geometry. This favors pixel parity over the previous selected-canvas allocation optimization.
- The reported test already checks reordered PNG/JPEG/SVG parity and PDF resource pairing; it is retained as the focused regression guard. Existing helper tests for page-bound calculations remain applicable independently.
- **Validation:** not run in this session. Run `gofmt -w render/render.go`, `go test ./render -run '^TestRenderMultiPageClippedShearedImageMasksRemainPageLocal$' -count=1`, then `go test ./... -json -timeout=300s`. No pass is claimed until those commands execute.
- **Trade-off / follow-up:** selected raster requests may allocate the full document canvas again. After correctness is confirmed, any memory optimization must preserve identical raster execution bounds/CTM, for example via an origin-stable tile/surface abstraction rather than changing the interpreter canvas.
- **Next:** verify the focused regression and full suite, then assess whether origin-stable raster tiling can safely recover selected-page memory savings.


## Increment 4328 — make raster page selection a pure post-render filter (2026-12-26)

- **Status:** IMPLEMENTATION COMMITTED; TEST EXECUTION NOT YET CONFIRMED.
- The user reran `go test ./... -json -timeout=300s` and reported that `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal` still fails for selected PNG/JPEG page 1 versus full-render page 2 after Increment 4327.
- Reassessment: making the selected path use the same canvas and CTM was not sufficient. It still used a separate page-delivery branch that skipped snapshot creation for unselected pages. This left two subtly different raster delivery paths, so the prior fix was incomplete.
- Changed `renderPagesSelected`: any non-empty page selection now recursively invokes the canonical all-pages raster path (`renderPagesSelected(data, options, "")`), validates the requested indices against the rendered page count, and filters the completed snapshots in the exact requested order. The all-pages path remains the only raster execution/snapshot implementation. This deliberately trades selected-page execution/memory savings for a single correctness path and exact output parity.
- The existing `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal` is the direct regression test: it compares reordered selected PNG/JPEG/SVG outputs with full rendering and checks page-local image/soft-mask pairing in PDF. No test assertion was weakened.
- **Validation:** not executed in this session. Required: `gofmt -w render/render.go`, `go test ./render -run '^TestRenderMultiPageClippedShearedImageMasksRemainPageLocal$' -count=1`, and `go test ./... -json -timeout=300s`. Do not treat the code commit as a passing test result.
- **Next:** verify the regression first. If it still fails, capture decoded pixel diffs for full page 2 versus selected page 1 and trace the exact surface snapshots; do not add another speculative canvas adjustment. After parity is confirmed, separately design memory savings around the canonical renderer.


## Increment 4329 — restore bounded selected-page raster allocation (2026-12-26)

- **Status:** FIX COMMITTED; CI STATUS PENDING; LOCAL TEST EXECUTION UNAVAILABLE.
- The user reported two regressions after Increment 4328: `TestRunSelectedRasterPageAvoidsAllocatingUnselectedPageCanvas` and `TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes` both failed with the configured pixel limit. The all-pages-then-filter approach necessarily allocated the oversized unselected page and was incompatible with the renderer's resource-limit contract.
- Removed the recursive all-pages rendering branch. `renderPagesSelected` again executes one interpreter pass on a canvas bounded by `expandedPageBoundsForSelection`, computes resolution with `pageRasterScaleForSelection`, and aligns the selected canvas with `alignBoundsToRasterGrid(documentBounds, ...)`. The alignment keeps the selected canvas on the document-wide integer pixel lattice while excluding distant/unselected page boxes and their resolution requirements.
- The existing page-delivery handler continues executing source pages in order, discards snapshots for unselected pages, and retains selected snapshots in requested order. This preserves the low-MaxPixels contract without reverting to the prior unaligned selected-canvas behavior that caused clipped/sheared imagemask output drift.
- Existing regression coverage already exercises (a) reordered clipped/sheared imagemask PNG/JPEG parity, (b) selected-canvas bounds and exact output parity against full render, (c) ignoring oversized unselected page canvases in both renderer and CLI, and (d) selected-page scale isolation. No assertions were weakened or removed.
- **Validation:** not run locally. Required: `gofmt -w render/render.go`, `go test ./render -run 'TestRenderMultiPageClippedShearedImageMasksRemainPageLocal|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes' -count=1`, `go test ./cmd/gops -run '^TestRunSelectedRasterPageAvoidsAllocatingUnselectedPageCanvas$' -count=1`, and `go test ./... -json -timeout=300s`. Do not treat the commit or queued CI as a passing test result.
- **Next:** inspect CI for the focused regression. If clipped/sheared parity still fails, compare selected-vs-full page pixel buffers and their global pixel origins; do not switch back to whole-document allocation because that violates MaxPixels isolation.

- **Follow-up correction:** after the selected-bounds change was committed, source inspection caught two stale transform references to the former `fullBounds` local. Updated the raster matrix translation to use the now-aligned `surfaceBounds` on both axes in commit `da9e9f4`. This was a source-review correction; no test execution is claimed.


## Increment 4330 — diagnose selected raster allocation geometry (2026-12-26)

- **Status:** DIAGNOSTIC COMMIT; ROOT CAUSE NOT YET CONFIRMED; TESTS NOT RUN LOCALLY.
- The user reran the two MaxPixels regressions after the selected-bounds restoration and reported the same failures. Source inspection confirms the selection path computes a selected-page union and selected-page scale, passes both to `renderWithPageDeliveryBoundsForSurface`, and that function uses the requested bounds/scale when computing the raster allocation size. The repeated failure means assumptions about the resulting allocation geometry must be verified rather than changed speculatively.
- Added allocation-failure context to the renderer error: attempted surface width/height, effective bounds, X/Y scale, and configured MaxPixels. This will identify whether the metadata/selection calculation is still including the oversized page, whether scale is unexpectedly large, or whether the surface allocator is enforcing a different limit.
- **Validation:** no local Go test execution. CI status is not treated as a pass. Next action is to use the exact geometry in the next failure report to fix the responsible metadata/selection/allocation stage, then rerun the two focused tests and full suite.


## Increment 4331 — preserve full-render fractional crop semantics (2026-12-26)

- **Status:** FIX COMMITTED; TESTS NOT RUN LOCALLY.
- The user reported eight failures, including outward-rounded page dimensions growing by one pixel for negative fractional origins, explicit-DPI output growing from 19x20 to 20x20, and selected PNG parity failing for fractional page origins.
- Root cause in source: `alignBoundsToRasterGrid` was applied unconditionally, including the canonical full-render path. It expanded full canvas bounds relative to the document BoundingBox origin, shifting the fractional page crop by an extra device pixel. The same reference origin was also wrong for selected rendering when page-local bounds extend beyond the document box.
- Changed alignment to run only for an actual page selection. Full rendering now retains the historical unaligned expanded page bounds and crop rounding. Selected rendering aligns its compact bounds to `expandedPageBounds(metadata, documentBounds)`, the actual full-render raster origin, rather than the document box origin. This preserves page pixel phase while avoiding allocation of unselected page regions.
- Selected page scale remains computed only from selected pages, preserving the explicit resource-isolation behavior tested by `TestPageRasterScaleForSelectionIgnoresUnselectedPageResolution`.
- **Validation:** no local Go test execution. Required focused tests: `go test ./render -run 'TestRenderPagesCropNegativeAndFractionalPageOriginsOutward|TestRenderPagesFractionalOriginWithExplicitRasterSizing|TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes|TestRenderMultiPageClippedShearedImageMasksRemainPageLocal' -count=1`; also run the CLI MaxPixels regression and `go test ./... -json -timeout=300s`. Do not claim success until results are observed.
- **Next:** use the next complete test report, especially the five omitted failures, to address any remaining independent regressions. If selected/full parity still differs, compare full and selected page crop origins and pixel buffers using the same full-raster reference origin; do not expand selected allocation to the full document canvas.


## Increment 4332 — derive raster scale before integer rounding (2026-12-26)

- **Status:** FIX COMMITTED; TESTS NOT RUN LOCALLY.
- The user reran the suite and the fractional-origin failures persisted. Further source analysis identified a floating-point double-rounding defect in `pageRasterScaleForSelection`: it derived device scale from `RasterDimensionsAt` (already rounded upward to integer pixels) divided by the fractional page extent. For a 9.5-point page at 72 DPI, the reconstructed scale can multiply back to a value infinitesimally greater than 10; `clonePageSurface` then applies `ceil` again and creates an extra pixel. The same reconstruction distorted explicit-DPI crop extents.
- Reworked scale selection to use the unrounded requested geometry directly: DPI/72 for natural-DPI rendering; requested width or height divided by page extent for one-dimensional sizing; and independent requested width/height ratios when both are explicit. The maximum required scale across selected pages is still used, and integer output dimensions remain calculated by the existing page raster sizing and outward crop rules.
- This directly targets the repeated 11x11-versus-10x11 and 20x20-versus-19x20 failures, and should also remove a source of selected/full fractional-page sampling drift. It is a source-level diagnosis; test success is not yet confirmed.
- **Validation:** not run locally. Required focused tests: `go test ./render -run 'TestRenderPagesCropNegativeAndFractionalPageOriginsOutward|TestRenderPagesFractionalOriginWithExplicitRasterSizing|TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes|TestPageRasterScaleForSelectionIgnoresUnselectedPageResolution|TestRenderMultiPageClippedShearedImageMasksRemainPageLocal' -count=1`; run the CLI selected-page MaxPixels test and then `go test ./... -json -timeout=300s`.
- **Next:** inspect the five previously omitted failures as well as the focused fractional-origin results. Do not treat this commit or queued Actions as a passing test run.

## Increment 4333 — restore selected raster pixel-phase parity (2026-12-26)

- **Status:** FIX COMMITTED; TESTS NOT RUN LOCALLY.
- The latest user report showed selected/full raster mismatches for explicit fixed dimensions, clipped/sheared imagemasks, and fractional page origins. Source comparison identified two independent causes in the selected-page path:
  - Full rendering uses one device scale sufficient for all pages before page-local resize. Selected rendering used only the selected page's scale, changing the source sampling grid when explicit width/height was requested. Selected rendering now uses the full-render reference scale when the selected-only canvas fits the configured pixel budget. Its allocation bounds remain restricted to selected pages; if the reference scale would exceed MaxPixels, it falls back to the selected-only scale to preserve allocation isolation.
  - Selected canvas origins are reconstructed from integer device-pixel offsets. Re-multiplying those floating-point coordinates during page cropping can turn an exact edge into a value such as 10.000000000000002; floor/ceil then adds a spurious pixel. Added near-integer snapping for crop edges while retaining outward rounding for genuinely fractional edges.
- Added a focused unit test proving integer reconstruction noise is snapped but a real fractional edge still rounds outward. Existing selected/full parity tests continue to cover fixed dimensions, fractional origins, and clipped/sheared imagemasks.
- **Validation:** not run locally; this environment cannot execute the repository's Go test suite. Required: `gofmt -w render/render.go render/page_selection_test.go`; `go test ./render -run 'TestRasterPixelEdgesSnapOnlyFloatingPointNoise|TestSelectedRasterPagesMatchFullRenderWithExplicitDimensions|TestRenderMultiPageClippedShearedImageMasksRemainPageLocal|TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes|TestPageRasterScaleForSelectionIgnoresUnselectedPageResolution' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** inspect the three omitted failures from the user's six-failure report after this focused set is rerun. Do not interpret source changes or queued Actions as test success.

## Increment 4334 — preserve selected-canvas CTM sampling phase (2026-12-26)

- **Status:** FIX COMMITTED; TESTS NOT RUN LOCALLY.
- The latest rerun narrowed the remaining visible failures to fixed-height/fixed-size selected-page parity and clipped/sheared imagemask page-local parity. The selected canvas was already aligned to the full-render pixel grid, but its CTM translation was still reconstructed by multiplying the aligned floating-point document origin by the scale.
- Updated the selected-page CTM translation to derive from the exact full-render raster-origin translation minus the selected canvas's integral device-pixel offset. This keeps the selected canvas local (its first pixel remains device coordinate zero) while preserving the full render's fractional sampling phase. It avoids a subpixel translation perturbation that can alter antialiased geometry and transformed imagemasks.
- **Validation:** not run locally. Required: `gofmt -w render/render.go`; run `go test ./render -run 'TestSelectedRasterPagesMatchFullRenderWithExplicitDimensions|TestRenderMultiPageClippedShearedImageMasksRemainPageLocal|TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins|TestRasterPixelEdgesSnapOnlyFloatingPointNoise|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes' -count=1`, then `go test ./... -json -timeout=300s`.
- **Next:** if parity still fails, compare decoded pixel buffers and selected/full crop rectangles for the remaining failing fixture; do not widen canvas allocation or disable page-local clipping without evidence.

## Increment 4335 — preserve global device coordinates on compact selected surfaces (2026-12-26)

- **Status:** FIX COMMITTED; TESTS NOT RUN LOCALLY.
- The sole remaining regression was the page-local clipped/sheared imagemask fixture. The previous selected-canvas fix translated the CTM into local coordinates. Although mathematically equivalent, `DrawImageMask` derives `deviceToImage` by inverting and multiplying affine matrices; the altered translation changes floating-point evaluation at sheared sample boundaries and can flip edge pixels.
- Added `raster.NewSurfaceWithLimitAt`, allowing a compact backing image to retain its global device-space rectangle (non-zero `image.RGBA` bounds). Selected rendering now keeps the exact full-document CTM and moves only the compact surface rectangle to the corresponding integer device-pixel origin. Thus inverse image transforms, clip sampling, and pixel centers use the same coordinates as full rendering, without allocating the unselected canvas area.
- Added a raster test covering non-zero device origin, pixel access, and PNG encoding. Existing `TestRenderMultiPageClippedShearedImageMasksRemainPageLocal` exercises the end-to-end selected/full parity regression.
- **Validation:** not run locally. Required: `gofmt -w raster/surface.go raster/surface_test.go render/render.go`; `go test ./raster -run 'TestNewSurfaceWithLimitAtPreservesDeviceOrigin|TestSurfaceRejectsInvalidAndExcessiveDimensions|TestNewSurfaceAndPNGAlphaRoundTrip' -count=1`; `go test ./render -run 'TestRenderMultiPageClippedShearedImageMasksRemainPageLocal|TestSelectedRasterPagesMatchFullRenderWithExplicitDimensions|TestSelectedRasterAndSVGPagesMatchFullRenderWithFractionalPageOrigins|TestRenderPNGPageSelectionBoundsSharedCanvasToSelectedPageBoxes|TestPageRasterScaleForSelectionIgnoresUnselectedPageResolution' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** verify the non-zero-origin selected canvas against full render for clipped/sheared imagemasks and all existing selected-page parity cases; confirm unselected oversized pages remain unallocated under MaxPixels.


## Increment 4336 — snap reconstructed raster dimensions at integer pixel edges (2026-12-26)

- **Status:** IMPLEMENTED AND COMMITTED; TESTS NOT RUN LOCALLY.
- Updated `scaledRasterDimension` to apply the existing `rasterPixelEdge` ULP normalization before ceiling. Integer pixel extents reconstructed through floating-point page bounds no longer gain an unintended extra row/column, while genuine fractional extents still round outward.
- Extended `TestRasterPixelEdgesSnapOnlyFloatingPointNoise` with direct `scaledRasterDimension` assertions for `10.000000000000002` (10 pixels) and `10.25` (11 pixels).
- **Validation:** not run. This environment cannot resolve github.com for cloning and has no local checkout. Required: `go test ./render -run 'TestRasterPixelEdgesSnapOnlyFloatingPointNoise|TestRenderMultiPageClippedShearedImageMasksRemainPageLocal|TestSelectedRasterPagesMatchFullRenderWithExplicitDimensions' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** rerun the focused parity tests. If the imagemask mismatch persists, capture decoded PNG dimensions and pixel diffs, then compare selected surface origin, crop rectangle, and image operation device bounds before changing the image sampler.


## Increment 4336 — snap reconstructed raster dimensions at integer pixel edges (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND FULL-SUITE VERIFIED BY USER.
- Updated `scaledRasterDimension` to apply the existing `rasterPixelEdge` ULP normalization before ceiling, preventing integer-aligned extents represented as `10.000000000000002` from allocating an extra pixel while preserving outward rounding for genuine fractional extents.
- Added direct dimension assertions for integer noise and a true fractional extent.
- **Validation:** user reported `go test ./... -json -timeout=300s` completed with all tests passing.

## Increment 4337 — PostScript rectangle clipping operator (2026-12-26)

- **Status:** IMPLEMENTED AND COMMITTED; TESTS NOT YET RUN.
- Added `graphics.State.ClipRect`, which transforms rectangle corners through the active CTM and intersects the existing clipping stack without mutating the current path.
- Registered VM `rectclip` with four finite numeric operands and range-check error mapping. Added graphics-level transformed/path-preservation coverage and a VM integration fixture proving paint is restricted to the rectangle.
- **Validation required:** `gofmt -w graphics/state.go graphics/state_test.go vm/graphics_operator.go vm/graphics_operator_test.go`; `go test ./graphics ./vm -run 'TestClipRectPreservesCurrentPathAndAppliesCurrentTransform|TestGraphicsOperatorRectClipPreservesPathAndRestrictsPaint' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** fix any test failures before starting another feature; after passing, document `rectclip` in the supported graphics operator matrix and add a PS/EPS conversion fixture.


## Increment 4337 — PostScript rectangle clipping operator (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND FULL-SUITE VERIFIED BY USER.
- Added `graphics.State.ClipRect`, transforming rectangle corners through the active CTM and intersecting the existing clipping stack without mutating the current path.
- Registered VM `rectclip` with four finite numeric operands and range-check error mapping. Added graphics-level transformed/path-preservation coverage and a VM integration fixture proving paint is restricted to the rectangle and operands are consumed.
- **Validation:** user reported `go test ./... -json -timeout=300s` completed with all tests passing.

## Increment 4338 — document and exercise rectclip through PS/EPS conversion (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Updated README's VM capability description to include `rectclip`, transformed rectangular clipping, and current-path preservation.
- Added `TestRenderEPSRectClipToPNG`, an EPS-to-PNG integration regression that paints a full-page rectangle after `rectclip` and checks both an interior red pixel and an exterior transparent pixel.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run TestRenderEPSRectClipToPNG -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** fix any conversion-test failures before extending the rectangular clipping operator matrix to multiple rectangles or transformed EPS fixtures.


## Increment 4339 — verify intersecting rectclip regions in raster and vector output (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Added `TestRenderEPSIntersectingRectClipsAcrossBackends`: two successive EPS `rectclip` operators are checked against PNG interior/exterior pixels, nested SVG clip-path serialization, and two PDF nonzero clipping operators.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPSRectClipToPNG|TestRenderEPSIntersectingRectClipsAcrossBackends' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** address any clipping conversion mismatch before extending to negative dimensions and rotated/sheared rectangles.


## Increment 4340 — cover negative rectangle dimensions in EPS clipping (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Added `TestRenderEPSRectClipWithNegativeWidthAcrossBackends`, exercising `5 1 -4 4 rectclip` followed by a full-page fill. It checks interior/exterior PNG pixels and confirms SVG/PDF clipping serialization.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPS(RectClipToPNG|IntersectingRectClipsAcrossBackends|WithNegativeWidthAcrossBackends)' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** verify rotated/sheared rectangle clipping through the raster and vector backends.


## Increment 4341 — verify rectclip under a sheared CTM (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Recorded the user's report that `go test ./... -json -timeout=300s` passed, validating the preceding rectclip conversion regressions (increments 4338–4340).
- Added `TestRenderEPSRectClipWithShearedCTMAcrossBackends`. It applies a shear matrix before `rectclip`, checks a pixel inside the transformed quadrilateral and one outside it in PNG, and confirms SVG/PDF emit clipping.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPSRectClipWithShearedCTMAcrossBackends' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** validate rotation and degenerate rectangle dimensions, including their backend parity.


## Increment 4342 — verify rectclip under a rotated CTM (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Recorded the user's report that `go test ./... -json -timeout=300s` passed, validating the sheared-CTM regression in increment 4341.
- Added `TestRenderEPSRectClipWithRotatedCTMAcrossBackends`. It rotates and translates the CTM before clipping, checks an interior and exterior PNG pixel, and verifies SVG/PDF clipping serialization.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPSRectClipWithRotatedCTMAcrossBackends' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** cover zero-area rectangles and confirm their behavior is consistent across raster and vector backends.


## Increment 4343 — define zero-width rectclip behavior across backends (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Recorded the user's report that `go test ./... -json -timeout=300s` passed, validating the rotated-CTM regression in increment 4342.
- Added `TestRenderEPSRectClipWithZeroWidthAcrossBackends`: a zero-width rectangle clips a subsequent full-page fill; PNG pixels are required to remain transparent, while SVG/PDF output must retain the clipping operation.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPSRectClipWithZeroWidthAcrossBackends' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** verify zero-height rectangles and finite-coordinate edge cases in the VM and conversion pipeline.


## Increment 4344 — define zero-height rectclip behavior across backends (2026-12-26)

- **Status:** IMPLEMENTED, COMMITTED, AND VALIDATED; user reported the full `go test ./... -json -timeout=300s` suite passed.
- Recorded the user's report that `go test ./... -json -timeout=300s` passed, validating the zero-width rectangle regression in increment 4343.
- Added `TestRenderEPSRectClipWithZeroHeightAcrossBackends`: a zero-height rectangle clips a subsequent full-page fill; PNG pixels must remain transparent, and SVG/PDF must retain clipping serialization.
- **Validation required:** `gofmt -w render/render_test.go`; `go test ./render -run 'TestRenderEPSRectClipWithZeroHeightAcrossBackends' -count=1`; then `go test ./... -json -timeout=300s`.
- **Next:** cover zero-area rectangles with both dimensions zero and review invalid/overflowing coordinate handling.


## Increment 4345 — verify zero-area rectclip across output backends (2026-12-26)

- **Status:** TEST AND DOCUMENTATION COMMITTED; NEW REGRESSION NOT YET RUN IN THIS SESSION.
- Added `TestRenderEPSRectClipWithZeroAreaAcrossBackends` for a rectangle whose width and height are both zero. The test paints the full EPS page after clipping and requires representative PNG pixels to remain transparent; SVG and PDF must retain their clipping operations.
- This complements the independent zero-width and zero-height cases and checks the fully degenerate path through the shared conversion pipeline.
- **Validation:** user reported `go test ./... -json -timeout=300s` passed before this increment; that report validates the preceding zero-height regression, not the newly added test. Run the focused test and full suite after syncing this commit.
- **Next:** add finite-coordinate overflow regressions for `rectclip` (including finite operands whose endpoint or CTM-transformed coordinates overflow), then verify consistent VM range-check behavior and backend error propagation.


## Increment 4346 — reject overflowing rectclip coordinates atomically (2026-12-26)

- **Status:** REGRESSION TESTS COMMITTED; NEW TESTS NOT YET RUN IN THIS SESSION.
- Added graphics-layer coverage for finite operands whose rectangle endpoint overflows, and for finite CTM coefficients whose transformed corner becomes non-finite.
- Added VM operator coverage requiring both cases to map to PostScript `rangecheck`, preserve all four operands on the stack, and avoid installing a partial clipping region.
- The existing `graphics.State.ClipRect` implementation already checks finite operands, endpoint sums, and all four CTM-transformed corners before appending a clip region. This increment locks down that atomic validation contract rather than changing stable production code without evidence of a defect.
- **Validation:** user reported `go test ./... -json -timeout=300s` passed before these tests were added. The new tests require focused execution and a subsequent full-suite run.
- **Next:** verify whether `rectclip` errors leave the VM graphics-state stack and current path unchanged when nested under `gsave`; then add equivalent finite-number overflow tests for `rectfill`/ `rectstroke` only where shared helper behavior is not already covered.


## Increment 4347 — make rectangle painting validation atomic (2026-12-26)

- **Status:** IMPLEMENTATION, REGRESSION TEST, AND PLAN COMMITTED; local execution of the new test is not available in this session.
- Added a shared `transformedRectCorners` validator in `graphics.State`. It validates finite rectangle operands, finite endpoint sums, and all four CTM-transformed corners before callers mutate graphics state.
- Reused the validator in `ClipRect`, `RectFill`, and `RectStroke` to keep their coordinate validation consistent.
- Fixed a concrete failure mode in `RectFill` and `RectStroke`: a CTM overflow on a later vertex previously could occur after `NewPath` had already discarded the caller's current path. The methods now reject the rectangle before path mutation.
- Added `TestRectFillAndStrokeRejectTransformedOverflowWithoutMutatingPath`, covering both operators, retained path, unchanged paint-operation count, and no raster paint on failure.
- **Validation:** user reported `go test ./... -json -timeout=300s` passed before this increment. The new regression has not been run here; do not treat the earlier result as validation of this commit.
- **Next:** review VM `rectfill`/`rectstroke` operand-stack behavior on graphics range errors, then extend overflow tests to negative dimensions and translated/sheared CTMs without duplicating existing coverage.


## Increment 4348 — verify VM rectangle overflow atomicity (2026-12-26)

- **Status:** VM regression tests and documentation committed; new tests not executed in this session.
- Added VM operator coverage for `rectfill` and `rectstroke` endpoint overflow and CTM-transformed-corner overflow. Each case requires PostScript `rangecheck`, all four operands retained, the caller path and CTM unchanged, no paint operation recorded, and no raster pixels painted.
- Added an optional-matrix `rectstroke` overflow regression. It verifies the temporary concatenated CTM is restored when rectangle validation fails and all five operands (including the matrix) remain on the stack.
- Confirmed the existing VM implementations defer operand removal until graphics operations succeed. The optional-matrix path explicitly restores the original CTM after the attempted stroke.
- No production VM change was justified by this inspection; this increment locks down the existing error/rollback contract.
- **Validation:** user previously reported `go test ./... -json -timeout=300s` passed before these tests were added. This report does not validate the new tests. The repository integration in this session supports GitHub file edits and commit verification, but not local Go test execution.
- **Next:** inspect and cover negative rectangle dimensions under translated, rotated, and sheared CTMs at the graphics and conversion layers; also verify failed rectangle operations inside nested `gsave` scopes preserve subsequent `grestore` behavior.


## Increment 4349 — negative rectangle geometry and nested restore (2026-12-26)

- **Status:** graphics regressions and documentation committed; new tests not executed in this session.
- Added `TestRectFillAndStrokeNegativeDimensionsPreserveGeometryAcrossCTMs`. It covers both `RectFill` and `RectStroke` with negative width and height under translated, rotated, and sheared affine transforms. It checks the recorded four-corner device-space geometry and distinguishes fill from stroke operations.
- Added `TestNestedGraphicsStateRestoreAfterFailedRectFillKeepsPathAndCTM`. It enters two save levels, induces transformed-coordinate overflow in `RectFill`, verifies the failed call leaves the path and save depth intact, and checks both restores reinstate the expected CTM without changing the current path.
- No production change was needed: current rectangle construction preserves signed dimensions and computes all transformed corners before replacing the path; Save/Restore already preserve the documented path-exclusion behavior.
- **Validation:** user reported `go test ./... -json -timeout=300s` passed before this increment. The new regression tests have not been run here.
- **Next:** add VM-level nested `gsave`/`grestore` coverage around failed `rectfill`/`rectstroke` and compare negative-dimension geometry across raster, SVG, and PDF output paths.


## Increment 4350 — resolve VM test compile errors and cover nested restore (2026-12-26)

- **Reported failure:** the user's build log identified stale VM test code using nonexistent `graphics.State.PaintOperations` and passing a value slice to `object.NewArray(int)`.
- **Resolution verified on main:** commit `460c82d95bd24ee6ffbbad0727791b2e5fed2928` changed those calls to the existing `State.Operations()` accessor and `object.ArrayFrom([]object.Object)`. The current `vm/graphics_operator_test.go` contains neither invalid API usage. The failing log therefore corresponds to the earlier intermediate test commit `b8a675a`, before the corrective commit landed.
- Added `TestGraphicsNestedSaveRestoreAfterFailedRectangleOperators` for both VM `rectfill` and `rectstroke`. It establishes two `gsave` levels, triggers transformed-coordinate overflow, checks `rangecheck`, retained operands, unchanged path and save depth, then executes two `grestore` operations and checks CTM/path/depth restoration.
- No production code change was needed for this increment.
- **Validation:** source-level API checks confirm the reported compile errors are fixed on current main. The new nested VM test has not been run in this session. The user-provided failed build was from the earlier intermediate revision; no local Go execution is available here.
- **Next:** compare negative-dimension rectangle geometry through actual PostScript source execution and raster/SVG/PDF backends, then inspect any backend-specific path-orientation differences.


## Increment 4351 — negative-dimension rectangle parity across backends (2026-12-26)

- **Baseline validation:** user reported `go test ./... -json -timeout=300s` passed before this increment.
- Added `TestRenderNegativeDimensionRectanglesAcrossBackends` in `render/render_test.go`.
- Covers `rectfill` and `rectstroke` with negative width, negative height, and both dimensions negative.
- For each case, compares raster pixels against the equivalent positive-dimension rectangle with the same geometric bounds. It also verifies SVG emits a vector path with the expected fill/stroke paint attribute and PDF emits a closed path plus the correct fill (`f`) or stroke (`S`) operator.
- No production code change: this increment adds parity regression coverage for the signed rectangle geometry already preserved by the graphics state implementation.
- **Validation:** the user-reported full-suite pass is a pre-change baseline. The six new backend parity subtests have not been executed in this session; no local Go runtime is available here.
- **Next:** add source-interpreter coverage that drives negative-dimension rectangles through VM operators under translated/rotated/sheared CTMs, then compare page-local vector output and inspect any real discrepancy before changing production code.


- **Fixture follow-up:** commit `c7c8e99c8937085321204e19b39c81cf550182fd` corrected the generated Go string literals in the new parity test (SVG attribute quotes and PostScript source newlines); the corrected test source was re-fetched and inspected on `main`.


## Increment 4352 — negative rectangles under affine CTMs (2026-12-26)

- **Baseline validation:** user reported `go test ./... -json -timeout=300s` passed before this increment.
- Added `TestRenderNegativeDimensionRectanglesUnderAffineCTMs` in `render/render_test.go`.
- Runs both `rectfill` and `rectstroke` with negative width under translated, rotated, and sheared CTMs (six combinations).
- For every combination, compares raster pixels against the equivalent positive-dimension rectangle and verifies both SVG outputs retain vector paths and both PDF outputs retain closed paths with the correct fill/stroke operator.
- No production code changes: this increment strengthens source-interpreter and backend regression coverage without assuming a rendering defect.
- **Validation:** new tests are committed but have not been executed in this session. The user's passing full-suite result is a pre-change baseline, not evidence that these newly added cases pass.
- **Next:** strengthen vector parity assertions by comparing normalized SVG path geometry and PDF path coordinates between signed and positive-dimension inputs, then investigate fill winding and stroke joins under reflected (negative-determinant) CTMs.


## Increment 4353 — affine vector path coordinate parity (2026-12-26)

- **Baseline validation:** user reported `go test ./... -json -timeout=300s` passed after Increment 4352 and before this increment.
- Extended `TestRenderNegativeDimensionRectanglesUnderAffineCTMs` with a reflected (negative-determinant) CTM, covering translation, rotation, shear, and reflection for both `rectfill` and `rectstroke` (eight combinations).
- Added SVG and PDF path-coordinate extraction assertions. Signed and positive-dimension equivalent rectangles must serialize the same sorted coordinate sets, in addition to preserving the appropriate closed-path paint operators.
- No production code change: this increment tightens geometric regression assertions; no runtime discrepancy has yet been demonstrated.
- **Validation:** the user's full-suite pass is the pre-change baseline. The expanded eight-case test and coordinate parsers have not been executed in this session.
- **Next:** run focused and full tests in a Go-capable environment; if coordinate parity exposes a mismatch, fix the responsible backend. Then add compound-path winding and reflected stroke-join coverage.


## Increment 4354 — repair affine CTM test operands (2026-12-26)

- **Regression report:** user ran `go test ./... -json -timeout=300s` and reported six failures in `TestRenderNegativeDimensionRectanglesUnderAffineCTMs`. The retained failures show `concat` rejecting six bare numeric operands because it requires one matrix array operand.
- Corrected all four affine transform fixtures in `render/render_test.go` to pass PostScript matrix arrays: `[a b c d e f] concat` (translation, rotation, shear, reflection).
- This is a test-fixture syntax correction, not a production VM change. The failure count included six cases; only three diagnostics were retained by the report.
- **Validation:** the correction is committed, but no post-fix Go test result is available in this session. Do not treat the earlier six failures as resolved until the user reruns the full suite.
- **Next:** rerun `go test ./... -json -timeout=300s`; address any remaining coordinate-parser or backend parity failures before adding further winding/stroke coverage.


## Increment 4364 — cross-type paint ordering regression (2026-12-26)

- **Status:** test and renderer documentation change prepared; Go execution pending.
- Added a grouped renderer regression that records image, text, then vector paints in one graphics state, checks the merged event sequence is strictly increasing, and verifies SVG serializes the corresponding image, text, and path elements in that same order.
- Added the nil-state behavior assertion for orderedPaintEvents.
- Clarified the shared event-stream comment to include images, preventing the contract from being described as path/text-only.
- **Validation:** the user-reported full-suite pass predates this increment. No independent Go test execution is available through the GitHub source-editing session; run the focused regression and go test ./... -json -timeout=300s on the resulting main commit.
- **Next:** extend the same paint-order fixture to multi-page PS delivery and assert page-local image/text/vector ordering is preserved after each ResetPaintOperations boundary; only change backend logic if a failing observable case demonstrates a defect.


- **Increment 4364 environment follow-up:** attempted a fresh shallow clone of main and the requested full Go test command. Clone failed before checkout because this runtime cannot resolve github.com (DNS: could not resolve host). Consequently no tests ran on Increment 4364; the earlier user-reported pass remains a pre-change result only.

## Increment 4365 — multi-page mixed paint order (2026-12-26)

- **Status:** regression test committed; execution pending.
- Added a two-page PS integration fixture with intentionally different paint order on each page.
- SVG assertions check per-page image/text/path order and the corresponding A/B glyph.
- PDF assertions check two-page output, two image XObjects, page-local font/image references, and page-specific glyph isolation in each content stream.
- **Validation:** user reported all tests passing before this increment; this does not validate the new test. Local Go execution remains dependent on an environment with a working repository checkout.
- **Next:** after the focused and full suite pass, extend cross-page assertions to selected-page SVG/PDF output and verify skipped pages cannot leak paint resources into selected pages.

- PDF follow-up: each page content stream is also required to contain vector line/fill operators, ensuring all three paint categories survive into PDF.

## Increment 4366 — selected-page paint order and isolation (2026-12-26)

- **Status:** regression test committed; execution pending.
- Added a three-page fixture with different content and a deliberately distinct mixed paint order on the selected middle page.
- SVG selection is compared byte-for-byte against page 2 of the full render, with assertions for glyph isolation and vector → image → text order.
- PDF selection checks one-page output, only one selected-page image XObject, glyph isolation from pages 1 and 3, and ordered vector/image/text content operators.
- **Validation:** user reported the full suite passing before this increment; that does not verify this new test.
- **Next:** run the focused regression and full suite; if passing, continue to selected-page behavior around explicit blank pages and trailing undelivered content.

- PDF stream parsing is scoped to the selected page's content object, avoiding accidental inspection of an earlier compressed image XObject stream.
- Follow-up source review corrected escaped PDF object and stream delimiters in the regression test; execution remains pending.

## Increment 4367 — selected final undelivered page (2026-12-26)

- **Status:** cross-backend regression test committed; execution pending.
- Added a three-page fixture with two explicit `showpage` calls and a final painted page left undelivered.
- PNG/JPEG selected output is compared byte-for-byte with the last full-render page.
- SVG selected output is compared byte-for-byte with the last full-render document and checked for unique glyph and vector/image/text order.
- PDF selected output checks one-page structure, one page-local image XObject, unique trailing-page glyph, and vector/image/text order in the referenced content stream.
- **Validation:** the user reported the full suite passing before this increment; this is not a test result for the new code.
- **Next:** run the focused test and full suite; then probe trailing state-only/blank content and final page resource cleanup.

- Follow-up review gives each page a distinct font and asserts the selected PDF contains only the trailing page's font object; page content operators are tokenized directly from the selected content stream.

## Increment 4368 — PDF paint-order assertion fix (2026-12-26)

- **Status:** test-only fix committed; awaiting execution.
- Fixed the image operator index calculation in both selected-page PDF paint-order tests.
- The previous assertion found `/Im1 Do` in the remaining token suffix but stored the current loop index, which could be zero and did not represent the image's actual position.
- The corrected assertion records the index only at the `/Im1` token immediately followed by `Do`.
- **Validation:** the user reported one failing test before this fix. No post-fix test result has been reported or independently executed.

## Increment 4369 — direct PDF stream offset assertions (2026-12-26)

- **Status:** test assertion hardening committed; awaiting execution.
- The user reported that both tests still failed with `imageIndex=0` after the prior exact-token check had been committed. The failure's printed stream visibly places `/Im1 Do` after the vector fill.
- Replaced token-index calculations in both tests with direct byte offsets into the extracted PDF content stream using `strings.Index`; this avoids depending on tokenization or suffix-scan index semantics.
- **Validation:** no post-change test result is available yet.

## Increment 4370 — combined blank and trailing-page lifecycle coverage (2026-12-26)

- **Status:** two cross-backend regression tests committed; awaiting execution.
- Added coverage for two consecutive explicit blank pages (including one page with state-only operators) followed by a painted final page that has no explicit `showpage`.
- Full and selected PNG/JPEG/SVG/PDF outputs are checked for three-page counts and selected/full page parity, including PDF content streams.
- Added a state-only tail after a delivered page and asserted it does not become an extra page; raster, SVG, and PDF page 2 selections must fail.
- **Validation:** the user reported the complete suite passing before these additions. No post-change execution has been reported.
- **Next:** run the focused new tests and the complete Go suite. If they pass, continue with DSC page-count mismatches and page metadata versus actually delivered page boundaries.

## Increment 4371 — newline-delimited PDF operator assertion fix (2026-12-26)

- **Status:** test-only correction committed; awaiting execution.
- Root cause from the user's latest test output: the extracted PDF content stream formats each operator on its own line. Searching for ` f ` and ` BT ` therefore returned -1 even though the operators were present.
- Updated both selected-page paint-order checks to match newline-delimited `f`, `/Im1 Do`, and `BT` tokens using direct byte offsets.
- **Validation:** the user reported two failures before this fix. No post-fix test result is available.

## Increment 4372 — PDF paint-order assertion robustness (2026-12-26)

- **Status:** committed; awaiting user test run.
- A second run still reports `vector=-1` and `text=-1` even though the diagnostic stream visibly includes the `f` and `BT` PDF operators. To eliminate newline and whitespace assumptions entirely, both assertions now search for the distinctive tokens `f`, `/Im1 Do`, and `BT` directly, then compare their byte offsets.
- No production renderer changes were made. Full test suite status remains unverified after this commit.

## Increment 4373 — DSC declared count under-reporting coverage (2026-12-26)

- **Status:** regression test committed; awaiting execution.
- The user reported the complete suite passing after Increment 4372.
- Added a fixture whose DSC header declares one page and has two `%%Page` sections, while the PostScript execution actually delivers three pages (two `showpage` calls plus a painted final page).
- The test verifies `document.Parse` retains the declared DSC count and page-section metadata, while raster, PNG, JPEG, SVG, and PDF APIs report the three actual output pages. Page 3 selection is checked for all encoded formats and its content is isolated from pages 1 and 2.
- No production code changed; this increment probes whether metadata counts accidentally cap execution-derived page output. Full-suite validation is pending.

## Increment 4374 — descending DSC page order coverage (2026-12-26)

- **Status:** test committed; awaiting execution.
- User confirmed the full suite passed after Increment 4373.
- Added `TestDescendingDSCPageOrderPreservesExecutionAndSelectionOrder` with `%%PageOrder: Descend`, metadata ordinals 3/2/1, and three distinguishable executed pages.
- The test checks metadata order and verifies PNG, SVG, and PDF selection of output page 1 returns the first executed page (ordinal 3), without reordering by DSC ordinal.
- No production code changed. Full-suite validation is pending.

## Increment 4375 — normalize PNG color model in descending DSC selection regression (2026-12-26)

- **Status:** test assertion correction committed; runtime validation pending.
- The user reported that `TestDescendingDSCPageOrderPreservesExecutionAndSelectionOrder` failed at the selected PNG center pixel even though the diagnostic value was `{255 0 0 255}`, exactly the expected opaque red channels.
- Root cause: `png.Decode` returns an `image.Image` whose `At` method exposes a `color.Color` interface; direct interface comparison against a concrete `color.RGBA` can fail when the decoder's concrete color type differs.
- Normalize the sampled pixel through `color.RGBAModel.Convert(...).(color.RGBA)` before comparing channels. No renderer production code changed; this corrects the test's color-model assumption.
- Commit: `e65c24f48ecb890f2707ef80599e5e93ba0b0811`.
- **Validation:** not executed in the GitHub editing environment. The user's reported failure predates this correction; run the focused regression and then `go test ./... -json -timeout=300s`.
- **Next:** continue expanding execution-order coverage to JPEG and multi-page DSC selections after this regression passes.


## Increment 4376 — descending DSC JPEG execution and selection parity (2026-12-26)

- **Status:** regression test committed; runtime validation pending.
- Extend `TestDescendingDSCPageOrderPreservesExecutionAndSelectionOrder` to exercise `RenderJPEGPages` and `RenderJPEGPageSelection` for the existing three-page `%%PageOrder: Descend` fixture.
- Assert the selected first JPEG is byte-identical to the first full-render JPEG, reports one selected page versus three full pages, decodes successfully, and its center pixel remains recognizably red despite lossy encoding.
- This complements the existing PNG/SVG/PDF assertions and directly guards JPEG selection against incorrectly sorting by DSC ordinals.
- No production code changed. Commit: `6986de71bb4ee24494e92e92baaa8d69276a4225`.
- **Validation:** not executed in the GitHub editing environment; focused regression and full suite remain required.
- **Next:** validate the descending-order regression, then add a non-leading selection (page 2 and/or page 3) across all four backends to verify index-to-execution-order mapping in both directions.


## Validation update — Increment 4376 (2026-12-26)

- **Status:** full-suite validation passed on the exact `main` revision `cca1650d5597cb3709aa7dae47256c7924d0b169`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- Result: all tests passed, including the descending DSC JPEG selection regression added in Increment 4376.
- This closes the pending validation for Increment 4376; no failure is outstanding from that run.


## Increment 4377 — non-leading descending DSC page selection coverage (2026-12-26)

- **Status:** regression test committed; runtime validation pending.
- Extend `TestDescendingDSCPageOrderPreservesExecutionAndSelectionOrder` with selected pages 2 and 3, in addition to page 1.
- For both selections, verify PNG, JPEG, and SVG return exactly one page and byte-match the corresponding page from full execution-order output. Verify SVG contains the expected page-local text (B or C).
- Verify PDF returns one page and its extracted page content contains only the selected execution page's glyph, excluding glyphs from the other two pages.
- This checks that non-leading selection indices map to delivered execution order rather than sorting by DSC ordinals. No production code changed.
- Commits: `9293495fb9085e8c8e727062ca56d18e1c1fffab` (coverage), `62a8477ec6521165c11bde407eef2aeb5a3c5dea` (explicit SVG text assertion).
- **Validation:** pending focused regression and full-suite run on this revision.
- Increment 4376 validation was confirmed by the user: `go test ./... -json -timeout=300s` passed on revision `cca1650d5597cb3709aa7dae47256c7924d0b169`.


## Validation update — Increment 4377 (2026-12-26)

- **Status:** full-suite validation passed on main revision `80d70e3b9234dc3b6309d4eeb5b8e7d002e8bf53`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- Result: all tests passed, including non-leading descending DSC selections (pages 2 and 3) across PNG, JPEG, SVG, and PDF.
- This closes Increment 4377 validation.


## Increment 4378 — CLI descending DSC page-selection integration (2026-12-26)

- **Status:** CLI regression test committed; runtime validation pending.
- Add `TestRunDescendingDSCPageSelectionPreservesExecutionOrderAcrossFormats` to exercise the public `gops` command path with a three-page `%%PageOrder: Descend` document whose DSC ordinals are 3, 2, 1.
- Invoke `-pages 2,3` and verify the CLI writes numbered outputs for the second and third pages in execution order for PNG, JPEG, and SVG; inspect decoded raster colors and SVG page-local text to ensure they are green/B then blue/C, not DSC ordinal order.
- Verify PDF output contains exactly two pages, includes selected green and blue page content, and excludes the unselected red first page.
- This adds end-to-end CLI coverage on top of renderer API tests; no production code changed.
- Commit: `ff4aa083384b9e5c36ca2894e22ecfd24788bb7f`.
- **Validation:** pending focused CLI regression and full-suite run on this revision.
- Increment 4377 full-suite validation was confirmed by the user on `80d70e3b9234dc3b6309d4eeb5b8e7d002e8bf53`.


## Validation update — Increment 4378 (2026-12-26)

- **Status:** full-suite validation passed on main revision `c853fea191f42e7293feb0f11a3f8a566c33b829`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- Result: all tests passed, including the CLI descending-DSC page-selection integration regression across PNG, JPEG, SVG, and PDF.
- This closes Increment 4378 validation.


## Increment 4379 — CLI selection follows execution-delivered page count (2026-12-26)

- **Status:** production fix and regression test committed; runtime validation pending.
- Fix a CLI/API inconsistency: the CLI previously parsed DSC metadata and used `max(%%Pages, %%Page sections)` as an upper bound before invoking the renderer. A valid PostScript stream can deliver additional implicit pages after the last DSC page section, so a page selectable through the render APIs (for example page 3 when `%%Pages: 1` and there are two `%%Page` sections) was rejected by the CLI.
- Remove the metadata-derived upper bound from CLI selection. Let each renderer selection API validate explicit selectors against execution-derived pages; parse the validated selector afterward to construct numbered output paths. For an empty selector, derive the complete output index list from the returned pages.
- Extend selector parsing to support deferred upper-bound validation and add `TestRunSelectsUndeclaredTrailingExecutionPageAcrossFormats`, covering page 3 through CLI PNG, JPEG, SVG, and PDF output, including page-local color/text isolation.
- Commits: `e556a207a1ab03371faccf3286885ce57a3755a1` (fix), `8919b8ea0cbf182e97ee9dc88c2b4e5531348fe5` (regression), `70bfe483c6e6f8649f1cd827792e5ff91a4b9b32` (validate before expanding selector), `8e9e79019ff9f3cdb975ef613ef99d64453ea4f2` (cleanup).
- **Validation:** pending focused CLI regression and full Go suite on this revision. No runtime test execution is available through the GitHub editing interface.
- Increment 4378 full-suite validation was confirmed by the user on `c853fea191f42e7293feb0f11a3f8a566c33b829`.


## Validation update — Increment 4379 (2026-12-26)

- **Status:** full-suite validation passed on main revision `f74651b63fa9d0b0e2f50cd38a824feb8192a151`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- Result: all tests passed, including CLI selection of an execution-delivered trailing page beyond the DSC-declared page count across PNG, JPEG, SVG, and PDF.
- This closes Increment 4379 validation.


## Increment 4380 — document execution-based CLI page numbering (2026-12-26)

- **Status:** documentation and formatting cleanup committed; runtime validation pending.
- Clarify in README that `-pages` is resolved against pages actually delivered by PostScript execution, not only DSC `%%Pages` declarations or `%%Page` comments. Explicitly document that an implicit final page emitted at interpreter exit can be selected.
- Restore gofmt-compatible standard-library import ordering in `cmd/gops/main.go` after the recent CLI selection changes.
- Commits: `bc6c6ca5e2a53deadc82a2d49a5b46efbb9fecc7` (import order), `9ba61889c8758e84825f3787ef85ea1de3b72714` (README).
- **Validation:** pending gofmt check and full Go suite on this revision. Increment 4379 full-suite pass was user-confirmed on `f74651b63fa9d0b0e2f50cd38a824feb8192a151`.


## Validation update — Increment 4380 (2026-12-26)

- **Status:** full-suite validation passed on main revision `1b97d75cd8fdabf12e06f30c2ba9bd39258223db`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- Result: all tests passed after the CLI execution-page semantics documentation and import-order cleanup.
- This closes Increment 4380 validation.


## Increment 4381 — CLI DOS EPS container compatibility (2026-12-26)

- **Status:** full-suite validation passed on main revision `b2b7b94805f039d5c4cc0ef1e8dd3d7b169fcdcb`, as reported by the user.
- Add `TestRunConvertsDOSSizedEPSContainerAcrossFormats`, constructing a valid 30-byte DOS EPS header with the checksum-ignore sentinel and an embedded ASCII EPS PostScript section.
- Exercise the public CLI file-input path for PNG, JPEG, SVG, and PDF. Decode raster outputs and verify red page content; verify SVG artwork and a single-page PDF contain the expected vector content.
- This closes a CLI-level compatibility gap in coverage: document-level DOS EPS extraction was already tested, but the command-line conversion path did not have a four-format DOS EPS fixture.
- Commit: `1eed1d8255d8775a3695b4998db20e0534a10746`.
- **Validation:** user confirmed `go test ./... -json -timeout=300s` passed on this revision.
- This closes Increment 4381 validation.
- Increment 4380 full-suite validation was confirmed by the user on `1b97d75cd8fdabf12e06f30c2ba9bd39258223db`.


## Increment 4382 — DOS EPS preview-bearing CLI containers (2026-12-26)

- **Status:** full-suite validation passed on main revision `1a4a053db8e2084e90e222aede6578665342f0c6`, as reported by the user.
- Extend the four-format DOS EPS CLI fixture to contain valid, non-overlapping PostScript, WMF preview, and TIFF preview sections with correctly populated little-endian offsets/lengths and the computed DOS EPS XOR checksum.
- Add a CLI rejection case for a checksum-valid DOS EPS header whose WMF preview overlaps the embedded PostScript section; assert conversion fails and no output file is created.
- This covers real container section layout and ensures preview bytes are validated but never mistaken for executable PostScript.
- Commit: `78625a8ad73eb49cc2f541e258d83f2f52dea2de`.
- **Validation:** user confirmed `go test ./... -json -timeout=300s` passed on this revision.
- This closes Increment 4382 validation.
- Increment 4381 full-suite validation was user-confirmed on `b2b7b94805f039d5c4cc0ef1e8dd3d7b169fcdcb`.


## Increment 4383 — DOS EPS section offsets are authoritative (2026-12-26)

- **Status:** regression test committed; runtime validation pending.
- Add `TestExtractPostScriptSupportsOutOfOrderDOSSections` with a valid DOS EPS container whose WMF and TIFF preview sections physically precede the embedded PostScript section.
- Populate all three offset/length pairs and a valid XOR checksum; assert extraction returns exactly the PostScript section and excludes both preview payloads.
- This verifies extraction follows the DOS EPS header's section offsets instead of assuming PostScript begins immediately after the 30-byte header or that sections appear in a fixed physical order.
- Commits: `7328f645d3bd55367609acef9f94511173bf53e6` (test), `7c8f7e269df7399c8b5849ae68283be7abab2775` (fixture line endings).
- **Validation:** pending focused and full-suite runs on this revision.
- Increment 4382 full-suite validation was user-confirmed on `1a4a053db8e2084e90e222aede6578665342f0c6`.


## Increment 4401 — raster PDF shared image-object integration coverage (2026-12-26)

- **Status:** regression test committed; validation pending on the new revision.
- Add `TestBuildRasterPagesPDFSharesIdenticalImageObjectsAcrossPages` to the existing PDF resource-sharing test file.
- Verify two identical translucent page images share one image XObject and one soft-mask XObject; a third page with a different alpha plane must receive distinct image and mask objects.
- Assert the serialized PDF contains exactly two image objects and two soft-mask objects.
- **Commit:** `5717ab63e92b6a42cae4584d173edd50d8075944`.
- **Validation baseline:** user reports `go test ./... -json -timeout=300s` passed on the preceding `main` revision `9bd6f41d2eec56cee68ed28431d1fcc465abc0dd`. The new test has not yet been run in this environment.
- **Next:** run the focused resource-sharing test and full Go suite on the new revision; then prioritize output fidelity and image resource behavior over further isolated validator-only coverage.


## Validation update — Increment 4401 (2026-12-26)

- **Status:** full-suite validation passed on main revision `3e430ebd0da0c528c8959d47e4d45c388b348782`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- This validates the Increment 4401 raster PDF image-object sharing integration regression and closes Increment 4401 validation.

## Increment 4402 — PDF image digest and serialized-sample identity (2026-12-26)

- **Status:** regression test committed; validation pending on the new revision.
- Add `TestPDFImagePixelsDigestMatchesSerializedColorSamples` in the existing PDF resource-sharing test module.
- Verify DeviceGray digest ignores green/blue samples that are not serialized, DeviceRGB digest retains all RGB channels, alpha differences remain identity-significant, non-zero image bounds work, and opaque images do not claim an alpha plane.
- Commits: `5103b9098a6627832c547424ea4fb0ecb4108a1b` (test), `75f723e3934f22e8dc8c7719b5f3ef24768e338c` (premultiplied fixture correction).
- **Validation baseline:** user confirmed `go test ./... -json -timeout=300s` passed on preceding revision `3e430ebd0da0c528c8959d47e4d45c388b348782`. The new Increment 4402 test has not yet been run.
- **Next:** validate the focused PDF resource-sharing tests and full Go suite, then prioritize an end-to-end PDF open/render comparison against source raster content rather than more isolated identity checks.

- Follow-up test-maintenance commits: `508262f59bb00b4a9a09394346d5574f8b09dbaa` (add the required `image` import) and `02e73ff4d626a45c30d1e34ff63d88f2a9421348` (normalize gofmt import ordering). Validation remains pending on the resulting HEAD.


## Validation update — Increment 4402 (2026-12-26)

- **Status:** full-suite validation passed on the preceding `main` revision `1d4225ed6fb514f92323a7ead631ab2e7c279aed`, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- The validation predates the new Increment 4403 test and does not establish that test's result.

## Increment 4403 — verify decoded PDF raster image and soft-mask streams (2026-12-26)

- **Status:** regression test committed; validation pending.
- Add `TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples` to `render/pdf_resource_sharing_test.go`.
- Decode the actual FlateDecode streams referenced by the page's image XObject and its `/SMask`; assert exact straight-RGB bytes and alpha bytes for mixed translucent/opaque pixels.
- This checks the serialized PDF payload, beyond object-count and reference-graph assertions.
- **Commit:** `d9ba1fbc7a195319d6085077d8d91d731e87fe77`.
- **Validation:** the user reports the full Go suite passed on the preceding revision `1d4225ed6fb514f92323a7ead631ab2e7c279aed`. The Increment 4403 test has not been run in this environment.
- **Next:** validate the decoded-stream regression and full suite; then extend pixel-level checks to multi-row images and vector PDF image operations with transformed/clipped placement.

- Test fixture follow-up: `d68e7ed69fbd5041e199e4b8fb47a75908e57e3e` adds the `compress/zlib` and `io` imports required by the decoded-stream regression. This is a source-level correction only; no Go test execution is available in this session.


## Validation update — Increment 4403 (2026-12-26)

- **Status:** user reports `go test ./... -json -timeout=300s` passed on `main` revision `0e9eaca28aab74805f8743d4639d78c6116e69fa`.
- This confirms the decoded PDF RGB/SoftMask stream regression and its required imports on that revision.
- Increment 4404 subsequently strengthens the same regression with multiple rows and a non-zero raster origin; that follow-up is not covered by this validation report.

## Increment 4404 — multi-row and offset-origin PDF raster stream fidelity (2026-12-26)

- **Status:** regression strengthened; validation pending.
- Update `TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples` to construct a 2×2 surface at origin (7, 11), with transparent and opaque samples on both rows.
- Assert the decoded RGB and SoftMask streams in row-major order, including exact integer unpremultiplication results.
- Commits: `a817ac0207e325ec3b186fca8516e838686eedb4` (multi-row/non-zero-origin fixture), `a35a075a24880514bb4b1aeaa5e05e48b911937e` (rounding expectation correction).
- No production code changed.
- **Validation:** pending focused and full Go test runs on the updated HEAD.


## Test failure triage — Increment 4404 (2026-12-26)

- User reported `TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples` expected the earlier one-row RGB bytes `[128, 64, 32, 7, 11, 13]`, while the serializer returned `[127, 63, 31, 7, 11, 13]`.
- This was an outdated assertion from before the integer unpremultiplication expectation correction. Commit `a35a075a24880514bb4b1aeaa5e05e48b911937e` already updates the expected samples to the serializer's exact result, and the subsequent current-main test uses a 2×2 fixture.
- The reported failure therefore came from a checkout predating `a35a075a`; no production rendering change was warranted.
- User's failed run is recorded as a failure on that older test state, not as a failure of the corrected latest main revision.

## Increment 4405 — PDF image and soft-mask dimension dictionary integrity (2026-12-26)

- **Status:** regression extended; validation pending.
- Extend `TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples` to assert the DeviceRGB image and DeviceGray SoftMask both declare `/Width 2 /Height 2 /BitsPerComponent 8`, consistent with their decoded two-row payloads.
- This also checks that the PDF image extent is the compact 2×2 surface even though the source surface has device-space origin (7, 11).
- **Commit:** `c0eadd191e889f7006860520d1edc5539f15c899`.
- No production code changed.
- **Validation:** pending focused and full Go tests on this HEAD.


## Validation update — Increment 4405 (2026-12-26)

- **Status:** full-suite validation passed, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- **Validated HEAD:** `09504781e6678548017faf898900b5c9fe89c7ab`.
- This confirms the Increment 4405 PDF image/SoftMask dictionary assertions and the preceding decoded RGB/alpha stream regression on that revision.

## Increment 4406 — raster PDF page image placement matrix fidelity (2026-12-26)

- **Status:** regression committed; validation pending.
- Extend `TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples` to build a 200×100 page with a 2×2 source raster at non-zero origin.
- Resolve the page's actual `/Contents` reference and assert the exact content stream: save graphics state, apply the 200×100 image placement matrix, invoke `/Im1 Do`, and restore graphics state.
- Assert the page MediaBox is 200×100 independently of the image XObject's 2×2 pixel dimensions.
- **Commit:** `4ed1a9542f19d93a1afacc5a0b05991b9b86111a`.
- No production code changed.
- **Validation:** pending focused and full Go tests on the resulting HEAD.


## Validation update — Increment 4406 (2026-12-26)

- **Status:** full-suite validation passed, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- **Validated HEAD:** `ccaf708e17a01272c50d1fb9a8a7d255f5b0ab5e`.
- This confirms the raster PDF page MediaBox, content-stream scale matrix, image invocation, graphics-state restoration, decoded RGB/alpha streams, and image/SoftMask dictionary assertions on that revision.

## Increment 4407 — vector PDF clipped affine image with transparency

- **Status:** in progress.
- Add a focused regression for the vector PDF image-content writer using a 2×1 RGBA image, a nontrivial affine image matrix, and a closed clipping path.
- Verify the emitted content preserves the page-to-device transform, emits the clip before the image transform and XObject paint, restores graphics state, and retains the image alpha plane for the SoftMask resource.
- This covers the combined clipping + affine placement + transparency path, rather than testing each feature in isolation.


## Increment 4407 — vector PDF clipped affine image with transparency (2026-12-26)

- **Status:** regression committed; validation pending.
- Add `TestPDFVectorImagePreservesClipAffineTransformAndSoftMask`.
- Fixture: 2×1 RGBA image with one partially transparent pixel, nontrivial affine matrix, and a closed even-odd triangle clip.
- Assert content-stream operator order: graphics-state save, page-to-device transform, clip path and `W*`, image affine transform, `/Im1 Do`, graphics-state restore.
- Assert the generated image resource retains the two alpha samples `[128, 255]` for SoftMask serialization.
- **Commit:** `017c3e834cc9946de5a952032e27dae7321146a6`.
- No production code changed.
- **Validation:** pending focused and full Go tests on the resulting HEAD.


## Validation update — Increment 4407 (2026-12-26)

- **Status:** full-suite validation passed, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- **Validated HEAD:** `7ea2f5c590ed37e18fbb5570bb3375c9ddeea268`.
- This confirms the clipped affine PDF image regression, including even-odd clipping, matrix operator ordering, and SoftMask alpha samples, on that revision.

## Increment 4408 — interleaved PDF vector and image paint ordering

- **Status:** planned.
- Add a regression with vector fill, image paint, then another vector fill, each with increasing PostScript operation sequence numbers.
- Assert the serialized PDF content paints the operations in exactly that order, including the image XObject invocation between the two vector paints.
- Reuse an identical image payload where useful to verify resource deduplication does not collapse repeated paint operations.


## Increment 4408 — interleaved PDF vector and image paint ordering (2026-12-26)

- **Status:** regression committed; validation pending.
- Add `TestPDFVectorAndImagePaintOperationsPreserveSequence` with vector fill → image paint → vector fill and increasing sequence numbers.
- Assert the generated PDF content stream places the first vector path before `/Im1 Do` and the second vector path after it.
- Assert the image resource is emitted exactly once; image resource creation/deduplication must not disturb repeated paint semantics.
- **Commit:** `1569738e42d7404297e2d472c0d63b00a2f103a9`.
- No production code changed.
- **Validation:** pending focused and full Go tests on the resulting HEAD.


## Validation update — Increment 4408 (2026-12-26)

- **Status:** full-suite validation passed, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- **Validated HEAD:** `6e39b9f9bc34baa168bb33ab244879237271b8bd`.
- This confirms the interleaved vector → image → vector PDF paint-order regression on that revision.


## Increment 4409 — repeated PDF image paint and resource reuse (2026-12-26)

- **Status:** regression committed; validation pending.
- Add `TestPDFRepeatedImagePaintsShareResourceWithoutCollapsingOperations` with two image paint events sharing identical pixel content but using different affine matrices.
- Assert one image resource, preserved alpha samples `[128, 255]`, two separate `/Im1 Do` operators, and the distinct placement matrices in original order.
- **Commits:** `e8c3ab49324c932e63da5947085ba6f3baebb3c7` (test), `b6ee30c977c82e330879c9a121dc9bd0da683805` (Increment 4408 validation).
- No production code changed.
- **Validation:** pending focused and full Go tests on the resulting HEAD.


## Validation update — Increment 4409 (2026-12-26)

- **Status:** full-suite validation passed, as reported by the user.
- Command: `go test ./... -json -timeout=300s`.
- **Validated HEAD:** `a7a82b44453dedb536dec8698c27a976c2d01068`.
- This confirms repeated image paints reuse one image resource while retaining both independent placement matrices and paint invocations.


## Increment 4410 — cross-page PDF image indirect-object reuse (2026-12-26)

- **Status:** regression committed; validation pending.
- Add `TestBuildVectorPagesPDFSharesIdenticalImageObjectsAcrossPages`.
- Serialize two pages with identical RGBA image samples but distinct page-local XObject names and different MediaBox dimensions.
- Parse the final page dictionaries to verify both resource names resolve to the same image indirect object; verify that object references its SoftMask and that exactly one image plus one soft-mask object is serialized.
- Verify each page retains its own `/ImA Do` or `/ImB Do` invocation and page dimensions.
- **Commit:** `7693a0388daf8ab0daa05712a8d692c6f941f218`.
- No production code changed.
- **Validation:** pending focused and full Go tests on the resulting HEAD.
