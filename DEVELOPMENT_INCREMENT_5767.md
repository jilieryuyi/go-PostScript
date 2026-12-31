# Increment 5767: compare EPS-to-PDF page geometry against real references

## Changes

Added `TestRenderEPSRepositoryCorpusPDFPageGeometry` in `render/eps_pdf_reference_test.go` for two real filled-icon pairs:

| Source EPS | Same-name PDF reference |
|---|---|
| `eps/icons/filled/accessible.eps` | `eps/icons/filled/accessible.pdf` |
| `eps/icons/filled/aerial-lift.eps` | `eps/icons/filled/aerial-lift.pdf` |

For each pair, the test parses the EPS page bounds, checks the reference PDF signature and MediaBox, renders the EPS to PDF, checks the rendered PDF signature and page content reference, and compares both PDF MediaBox dimensions against the EPS page width and height with a 0.01 pt tolerance.

This is a page-geometry and basic page-structure regression. It does not claim full PDF visual equivalence, page-content semantic equivalence, or byte-for-byte matching.

## Validation

**Pending local execution.** Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s
```
