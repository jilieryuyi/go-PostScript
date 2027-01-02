# Development Increment 6019: Parse SVG Path Data Grammar

## Scope

Replace the EPS corpus SVG reference validator's command-presence heuristic with a focused parser for SVG path data. A path should count as drawable only when its command sequence is syntactically coherent, has the required operands, and contains a drawing segment.

## Changes

- Parse all SVG path command families: moveto, lineto, horizontal/vertical lineto, cubic and smooth cubic curves, quadratic and smooth quadratic curves, elliptical arcs, and closepath.
- Require the first command to be moveto; reject unknown commands, missing operands, malformed number tokens, illegal separators, and non-finite values.
- Validate elliptical-arc radii and binary large-arc/sweep flags.
- Apply SVG's implicit lineto behavior to repeated moveto coordinate pairs, including comma-separated pairs.
- Preserve the distinction between move-only/close-only paths and paths that contain actual drawing segments.
- Add positive cases across command families and negative cases for truncated groups, invalid arc flags/radii, malformed separators/tokens, and paths that do not begin with moveto.
- This parser is deliberately scoped to EPS corpus reference validation; it does not replace the production renderer's SVG serializer or claim complete SVG document/CSS validation.

## Validation

- **IMPLEMENTED / LOCAL VALIDATION PENDING**
- Run: `go test ./render -run '^TestValidateEPSCorpusSVGReference$' -count=1`
- The current root `debug.log` contains only Increment 6005 results and does not validate this increment.
