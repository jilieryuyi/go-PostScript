# Increment 5767: compare EPS-to-PDF page geometry against real references

## Changes

Added `TestRenderEPSRepositoryCorpusPDFPageGeometry` in `render/eps_pdf_reference_test.go` for two real filled-icon pairs:

| Source EPS | Same-name PDF reference |
|---|---|
| `eps/icons/filled/accessible.eps` | `eps/icons/filled/accessible.pdf` |
| `eps/icons/filled/aerial-lift.eps` | `eps/icons/filled/aerial-lift.pdf` |

The test parses the EPS page bounds, validates the same-name PDF signature and positive MediaBox dimensions, renders the EPS to PDF, checks the rendered PDF signature and page content reference, and compares the generated PDF MediaBox dimensions against the EPS page width and height with a 0.01 pt tolerance.

## Validation history and correction

The first local run failed for both fixtures because the test incorrectly required the same-name reference PDF's full-page MediaBox to equal the EPS artwork bounds. The log showed both reference PDFs use a 595 × 842 pt (A4) page, while the EPS bounds are 151 × 151 pt and 136 × 144 pt. This is a test-assumption defect: the reference PDF page includes margins and must not be treated as the EPS artwork's page box.

The test was corrected: reference PDF MediaBox is now checked only for valid positive dimensions; only the newly rendered PDF is compared with the EPS bounds. This retains the reference PDF as a real, inspected fixture without making a false page-size equivalence claim.

**Verified after correction.** The root `debug.log` checked out `714ffb8` and ran `go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This remains page-geometry/basic-structure coverage, not full PDF visual equivalence.
 -count=1 -v -timeout=120s`. Both `accessible` and `aerial-lift` passed; package result `ok github.com/jilieryuyi/go-PostScript/render 2.257s` (exit 0). The initial A4-page assumption failure and the corrected behavior are retained above.

The PDF test is page-geometry/basic-structure coverage only, not full PDF visual equivalence.

**Validation pending after correction.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```

This remains page-geometry/basic-structure coverage, not full PDF visual equivalence.
