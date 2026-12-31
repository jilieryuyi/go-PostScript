# Increment 5877 — verify Reader parity for selected PDF soft masks

## Change
- Extended `TestRenderPDFPageSelectionOmitsUnselectedDistinctSoftMask` to render the same real three-page PostScript `imagemask` input through `RenderPDFPageSelectionReader`.
- Asserted identical page counts and byte-for-byte output against the byte-slice API for reverse-order selection `3,1`.
- This specifically covers the Reader entry point for the distinct-unselected-soft-mask regression without changing production rendering code.

## Validation
- The latest checked root `debug.log` confirms the preceding real EPS PDF page-selection regression passed (`render 4.383s`, exit 0).
- That log does not include the Increment 5876 distinct-soft-mask regression or this Reader parity assertion.
- **Pending:** `go test ./render -run '^TestRenderPDFPageSelectionOmitsUnselectedDistinctSoftMask$' -count=1 -timeout=120s`.
- No new test pass is claimed.

## Next
- Run the focused regression and inspect the next root `debug*.log`.
- If it passes, continue with real PS/EPS PDF page-selection and resource-fidelity gaps rather than broad language-coverage work.
