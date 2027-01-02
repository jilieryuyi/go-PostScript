# Development Increment 6066

## Real EPS/PDF reference validation

Strengthened `TestRenderEPSRepositoryCorpusPDFPageGeometry` for the repository's real same-name EPS/PDF corpus. In addition to checking the reference PDF signature and MediaBox, sampled fixtures now resolve the reference page's `/Contents` object through the existing PDF test helper and require a non-empty decoded content stream. This closes a gap where a truncated or structurally incomplete PDF with a valid header and parseable MediaBox could pass the reference-side checks.

The test continues to render the actual EPS source through the raster, PNG, JPEG, SVG, and PDF backends and checks generated output structure and geometry. The sample selection remains deterministic and bounded per directory.

The root `debug.log` remains an Increment 6005 result, not a verification result for this change. Local Go tests were not run in this environment.
