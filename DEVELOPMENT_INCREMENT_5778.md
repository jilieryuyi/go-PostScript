# Increment 5778: implement PostScript rlineto


## Increment 5778 — implement PostScript rlineto

- The supplied root `debug.log` identifies the exact `time-duration-60.eps` failure: `vm: undefined name: rlineto` at byte range 610:617. The EPS Cairo prolog uses `rlineto` in its `/re` rectangle helper; the standard VM graphics registry previously exposed `lineto` but omitted `rlineto`.
- Added `graphics.State.RLineTo`, applying the CTM linear transform to the displacement without applying translation, then appending a native line segment from the existing current point. Invalid/non-finite values and missing current points are rejected without mutating the path.
- Registered the VM `rlineto` operator with numeric operand validation, PostScript `no current point`/`rangecheck` error mapping, and operand preservation on failure.
- Added graphics-state and VM tests for transformed relative coordinates, currentpoint integration, operator registration, and failure behavior.
- The debug log's 547 SVG subtest failures include the old `same-name SVG viewBox size` assertion and were generated against the pre-5777 helper. The current main helper no longer compares reference SVG dimensions to EPS bounds; rerun after this increment before interpreting SVG results.
- The VM integration regression now uses a translated, non-uniformly scaled CTM and verifies that `rlineto` transforms only the relative displacement: `1 2 moveto 4 5 rlineto` under `[2 0 0 3 10 20]` ends at device point `(20,41)`.
- **Validation pending:** `go test ./graphics -run '^TestRLineTo' -count=1`; `go test ./vm -run '^(TestGraphicsOperatorRelativeLineTo|TestGraphicsOperatorRelativeLineToPreservesOperandsOnError|TestGraphicsOperatorNamesAreRegistered); then rerun `go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences/time-duration-60.
 -count=1`; then rerun `go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences/time-duration-60
 -count=1 -v -timeout=120s`.
 -count=1 -v -timeout=120s`.
 -count=1`; then rerun `go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences/time-duration-60
 -count=1 -v -timeout=120s`.
