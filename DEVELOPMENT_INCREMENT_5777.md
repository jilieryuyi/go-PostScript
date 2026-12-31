# Increment 5777: correct SVG reference geometry assumptions and expose PNG render error


### Increment 5777 — correct SVG reference geometry assumptions and expose PNG render error

- Read the latest `debug.log`: the 1,379-pair PNG corpus still has one failure, `time-duration-60`, and the cleanup diagnostic identifies the failure stage as `RenderPNG`; the original returned error was not retained in the log. The package exits 1 after 45.206s.
- The 1,379-pair SVG corpus test fails broadly because many reference SVG viewBoxes are translated/tightly cropped and legitimately differ from the EPS DSC page dimensions. The prior assertion incorrectly equated reference viewBox dimensions with EPS page dimensions.
- Changed the SVG test to validate reference SVG viewBox syntax/positive dimensions and painted paths independently, while retaining the strict generated-SVG-to-EPS page-size check and non-empty painted output requirement.
- Enhanced PNG failure cleanup logging to include the exact underlying error returned at each stage, especially `RenderPNG`; no source sample is excluded and the 0.70 IoU threshold remains unchanged.
- **Validation pending:** `go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=180s`.
- **Status:** prior full-corpus PNG run had one unresolved renderer error; prior SVG run was invalidated by the test's bad reference-canvas assumption. This increment is not yet locally verified.
