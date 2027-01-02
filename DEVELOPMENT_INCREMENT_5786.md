# Increment 5786: implement PostScript rmoveto

## 2026-12-31 — Increment 5786: implement PostScript rmoveto

- The refreshed root `debug.log` confirms the PDF sampling and indexing unit tests pass, while the expanded real EPS/PDF corpus test fails on three `ps-samples` fixtures because the VM reports `undefined name: rmoveto`.
- Implemented `graphics.State.RMoveTo`: it requires an existing current point, transforms the relative displacement with the CTM linear component only, and starts a new subpath at the resulting device-space point. It validates finite inputs/results before mutating path state and updates the text position consistently with `MoveTo`.
- Registered the standard VM `rmoveto` operator using the same numeric validation, operand-preservation-on-error, and `nocurrentpoint` mapping used by the absolute `moveto` operator.
- Added graphics-state and VM regressions for translated/non-uniformly scaled CTMs, user-space `currentpoint`, new-subpath semantics, missing current point, invalid input atomicity, operand preservation, and operator registration.
- **Validation pending:** run the focused graphics and VM tests, then rerun the real EPS/PDF corpus test. No pass is claimed for this increment until fresh local results are supplied.
- This addresses the exact missing operator reported by `Graphs.eps`, `Ukulele_AkkordeD.eps`, and `hmmVorlage.eps`; those source fixtures remain in the corpus and are not skipped.

