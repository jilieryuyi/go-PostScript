# Increment 5911 — cover long-axis resampling edge coverage

## Change

- Add 9×1→2×1 and transposed 1×9→1×2 grayscale reference cases.
- Place the only non-zero sample at the far edge of the source plane and assert the exact area-weighted result `[0, 57]`.
- Verify that the first destination pixel remains zero and that the final source pixel contributes proportionally to the last destination pixel on either axis.
- Keep both regressions in the existing `render/eps_pdf_reference_test.go` table.

## Validation

Verified locally from the user-provided root `debug.log`:

`go test ./render -run '^TestAreaAverageGrayForReference
 -count=1 -timeout=60s` passed (`render 4.121s`, exit 0).
