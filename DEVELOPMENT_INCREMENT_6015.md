# Increment 6015 — reject SVG drawing data without numeric coordinates

- Reviewed the current root `debug.log`: it contains only the Increment 6005 filled-EPS PNG reference run (27 pairs, `render 3.465s`, exit 0). It provides no validation evidence for Increments 6006–6014 or this increment.
- Found that `validSVGPathNumbers` returned true when its numeric-token scan found no numbers. This allowed coordinate-free path/point strings to make an otherwise empty SVG appear drawable.
- Require at least one numeric token while retaining the existing non-finite and float-range checks. Add regressions for arbitrary text and command-only path data, and for coordinate-free polyline/polygon point lists.
- No rendering backend behavior is changed; this tightens the real-EPS SVG-reference corpus validator.
- **Local validation pending:** `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`.
