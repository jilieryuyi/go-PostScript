# Increment 5794: validate SVG output across the real EPS corpus

## Passing baseline

The root `debug.log` records a successful focused run after the codec import corrections. All 44 deterministic EPS/PDF sample pairs across 11 directories passed, including raster visibility, PNG pixel equality, JPEG decoded dimensions and bounded RGB error, and PDF page/content checks.

## Change

The existing corpus test now calls `RenderSVG` for every selected EPS fixture and parses the output with Go's XML decoder. It requires:

- An SVG root element in the SVG namespace.
- Positive numeric width and height.
- A four-value positive `viewBox` whose dimensions match the viewport.
- At least one drawable path, text, image, or basic shape element.

This checks vector document structure and content rather than only successful serialization.

## Validation

The previous successful log predates this SVG assertion. The updated test remains unvalidated until the focused command is run:

```sh
go test ./render -run '^(TestEvenlySpacedEPSPDFSampleIndices|TestIndexEPSPDFReferences|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -v -timeout=180s
```
