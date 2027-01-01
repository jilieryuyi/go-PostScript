# Increment 5942 — repair render test fixture compilation

## Finding

- The latest root `debug.log` shows the focused Increment 5941 render regression failing during package setup, before the test body ran.
- The compiler identifies `render/render_test.go:41355`: two adjacent Go string literals in `TestRenderEPSMultipleProcedureImagesKeepTheirOwnPDFSoftMasks` were missing the `+` concatenation operator.
- The focused VM regression `TestImageDictionaryMultipleDataSourcesMixesFileAndProcedurePlanes` passed in 3.079s in the same log.

## Change

- Restore the missing `+` between the second EPS image command and the following `grestore` string. This is a fixture syntax repair; it does not alter renderer behavior.

## Validation

- The repair is committed, but the GitHub editing environment cannot execute Go tests. Re-run the focused render regression locally:

```sh
go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1
```


## Follow-up — correct partial-image regression geometry

- The latest root debug.log confirms the render package compiles and the partial-interpolation test runs, but the test's source ImageMatrix maps the only complete row away from the asserted output rows.
- Change the fixture ImageMatrix vertical scale from `-2` with translation `4` to `0.5` with zero translation, mapping source row 0 to output rows 0–1 and the unavailable row to rows 2–3.
- Renderer behavior remains unverified until the focused test is rerun.
