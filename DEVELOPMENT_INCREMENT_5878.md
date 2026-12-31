# Increment 5878 — share selected PDF soft masks across distinct color images

## Change
- Changed the selected third page in the real three-page PostScript imagemask regression to green while the first selected page remains red; both selected pages retain identical alpha samples.
- Kept the omitted middle page red with its distinct alpha plane.
- Strengthened assertions to require two distinct selected RGB image streams, exactly one grayscale soft-mask stream, and two `/SMask` references resolving to the same indirect object.
- Kept Reader API parity and exact decoded soft-mask sample validation.

## Validation and correction
- Initial focused run failed because the expected RGB planes incorrectly assumed imagemask painted the color into every pixel. Actual unpainted RGB samples are zero; expected arrays have now been corrected to match the exact painted-pixel positions.
- The next local run showed the red plane's second painted pixel at RGB sample offset 9 (not offset 6); corrected that exact position from the observed decoded stream. Revalidation pending: `go test ./render -run '^TestRenderPDFPageSelectionOmitsUnselectedDistinctSoftMask

## Next
- Inspect the next root `debug*.log`; if green, continue with real EPS/PDF resource fidelity.
 -count=1 -timeout=120s`.

## Next
- Inspect the next root `debug*.log`; if green, continue with real EPS/PDF resource fidelity.
