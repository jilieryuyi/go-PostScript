## Current continuation — Increment 5424

- Read root `debug.log`: the previous 8-bit planar EPS regression passed (2.977s), but the new sub-byte integration regression failed in PNG exact-pixel checks for 2-bit and 4-bit cases; 1-bit passed.
- Compared the actual samples against the generated expected rows. The mismatch is a complete vertical row reversal, not bit corruption: for each failing depth, output row 0 matches input row 1 and output row 1 matches input row 0. The 1-bit pattern masked the reversal because its row pattern repeats every two rows.
- Corrected the multi-row EPS fixture to use the conventional vertically flipped image matrix `[1 0 0 -1 0 height]`, keeping the packed source rows and expected decoded samples unchanged.
- No production code change is justified by the evidence so far. The corrected focused regression is committed but awaits a new local run.
- **Next:** rerun the sub-byte render regression; if PNG/SVG/PDF pixels pass, review JPEG and all backend paths before expanding source-chunk combinations.
