# Increment 5787: implement PostScript rcurveto

## 2026-12-31 — Increment 5787: implement PostScript rcurveto

- Reviewed the latest root `debug.log`: PDF sample selection and reference indexing pass; 43 of 44 sampled EPS/PDF corpus cases pass. The previous `rmoveto` failures are resolved for `Graphs.eps` and `Ukulele_AkkordeD.eps`. The remaining `hmmVorlage.eps` case now reaches an undefined `rcurveto` operator.
- Implemented `graphics.State.RCurveTo`. It derives both control points and the endpoint from the current device-space point plus CTM-linear-transformed relative displacements, excluding CTM translation. It preserves the native cubic path segment and uses the existing adaptive flattening path for raster painting. Invalid values and missing current points are rejected before path mutation.
- Registered the VM `rcurveto` operator with six-operand numeric validation, PostScript `nocurrentpoint` mapping, range-check mapping, and operand preservation on failure.
- Added graphics-state and VM regression coverage for translated/non-uniform CTMs, native cubic control points/endpoints, user-space `currentpoint`, missing current point, invalid-input atomicity, operand preservation, and operator registration.
- **Validation pending:** rerun the focused graphics/VM tests and the 44-case EPS/PDF reference corpus test. The previous corpus run predates this change and remains failed; no new pass is claimed.
- The real `hmmVorlage.eps` fixture remains in the corpus and is not skipped.

