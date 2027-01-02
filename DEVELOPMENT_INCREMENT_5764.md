# Increment 5764: require non-empty vector geometry in EPS/SVG corpus checks

## Change

Strengthened the existing `testRenderEPSRepositoryCorpusSVGGeometry` helper in `render/render_test.go`.

The helper already checked that the same-name reference SVG and newly rendered SVG have viewBox dimensions matching the source EPS BoundingBox within 0.01 pt. It now additionally requires both documents to contain at least one vector `<path>` element.

This guards against a false positive where a backend emits an empty SVG with a correct page viewBox. The check applies to the existing `ad-circle`, `adjustments-horizontal`, `ad`, and `adjustments` repository fixtures. It deliberately does not claim path-by-path equivalence or full visual fidelity.

## Validation

**Pending local execution.** The latest root `debug.log` predates this change and therefore cannot validate it.

Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusAdCircleSVGGeometry$' -count=1 -v -timeout=120s
```

Do not mark this increment verified until the command's actual local output is reviewed.
