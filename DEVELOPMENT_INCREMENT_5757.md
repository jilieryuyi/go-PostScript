# Increment 5757: correct PDF geometry reference assumption

## Previous run result

The root `debug.log` shows the focused real-EPS test ran after pulling `a131885` and failed with exit code 1:
```
rendered PDF page size = 150.0000 x 150.0000 pt; same-name reference = 595.0000 x 842.0000 pt
```
This is a confirmed test failure.

## Diagnosis

The checked-in same-name PDF is an A4-sized document (595 x 842 pt), while the EPS fixture has a 150 x 150 pt bounding box. The reference PDF therefore uses a different page layout and cannot serve as a direct page-size oracle for the EPS renderer. The previous assertion incorrectly assumed the two containers shared page geometry.

## Correction

The test still reads and validates the same-name PDF reference, including its PDF signature and positive, parseable first-page MediaBox dimensions. It now compares the generated PDF MediaBox against the actual source EPS page bounds from `document.Parse`, with a 0.01 pt tolerance. The reference PDF's page size is retained in failure diagnostics but is not treated as the expected EPS page size.

This is a page-geometry check, not a comparison of PDF visual content or vector semantics.

## Validation status

The correction is committed but not yet tested. Run:
```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusGridGoldenRatio$' -count=1 -v -timeout=120s
```

## Corpus policy

Use real checked-in `/eps` sources and inspect their same-name reference outputs, but establish whether a reference uses matching page geometry before treating it as a direct dimensional oracle. Never modify reference artifacts.
