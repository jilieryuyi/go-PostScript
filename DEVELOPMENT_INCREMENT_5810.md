# Increment 5810: account for known empty outline SVG references

## Evidence

The newest root `debug.log` only ran the previous SVG page transform/viewport tests (`render 2.518s`, exit code 0). It did not run Increment 5809's outline corpus tests.

The Git tree inventory confirms 5,750 EPS, PNG, SVG, and PDF files each in `eps/icons/outline`. Five SVG references are zero-byte legacy fixtures:

- `file-diff.svg`
- `math-greater.svg`
- `message-2-code.svg`
- `photo-sensor-3.svg`
- `refresh-off.svg`

## Change

Added exactly these five paths to the known-empty SVG reference allowlist in `render/render_test.go`. The EPS sources are still rendered and the generated SVG page geometry and vector paths are still validated. Empty references at any unlisted path continue to fail.

## Validation

The outline PNG/SVG corpus groups remain unverified on this revision. Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=600s
```
