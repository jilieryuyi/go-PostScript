# Increment 5802: compare generated SVG page dimensions with EPS bounds

## Change

Strengthened `TestRenderEPSRepositoryCorpusPDFPageGeometry`, which already renders 44 deterministic real EPS files selected from the repository's `eps/` corpus and parses each source's DSC page bounds.

For every sampled EPS, the generated SVG root `width` and `height` must now match the parsed EPS page width and height within 0.01 PostScript points. This closes the previous gap where a positive viewport and a self-consistent `viewBox` could still be dimensionally wrong relative to the source page.

The existing same-name SVG reference validation remains independent: reference SVGs may be translated or tightly cropped, so their own viewBox dimensions are not incorrectly equated with the EPS page dimensions.

## Validation

The latest supplied root `debug.log` exited 0 for the corpus/index/PDF geometry test group, but its command did not include `TestSVGPageViewport`. It therefore does not validate Increment 5801's newly added direct viewport tests.

Both the direct fractional/invalid viewport tests and the strengthened real-corpus geometry assertions are pending local execution.

**Focused command:**

```sh
go test ./render -run '^(TestSVGPageViewport|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```

No local test pass is claimed for this increment.
