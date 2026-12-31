# Increment 5811: remove per-pixel ULP stepping from round-join coverage

## Evidence

The latest root `debug.log` records the outline-icon PNG reference corpus test timing out after 10 minutes. The last active sample was `eps/icons/outline/world-down.eps`. Its stack repeatedly enters `graphics.withinSquaredRadius` from `drawJoinDiskAffine`, while rasterizing round joins.

## Change

Replaced the loop that advanced the squared-radius boundary by up to 32 calls to `math.Nextafter` for every candidate pixel with an equivalent bounded IEEE-754 bit-pattern advance. For non-negative finite squared radii, incrementing the positive float bit pattern advances one representable value; adding 32 (saturating at the largest finite float) preserves the same 32-ULP inclusive tolerance.

The existing `TestWithinSquaredRadiusUsesULPBoundaryTolerance` covers a 16-ULP inside-boundary perturbation, a 64-ULP outside-boundary perturbation, and zero-radius behavior.

## Validation

**Pending local execution.** The latest log's 10-minute timeout is a failure, not a successful corpus run. Run the focused graphics regression first:

```sh
go test ./graphics -run '^TestWithinSquaredRadiusUsesULPBoundaryTolerance$' -count=1
```

Then rerun the isolated expensive EPS sample before restarting the complete corpus:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconPNGReferences$/^world-down$' -count=1 -v -timeout=120s
```

Do not claim the full outline corpus verified until the PNG and SVG groups complete successfully.
