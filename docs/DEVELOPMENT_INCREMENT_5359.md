## Increment 5359 — correct boundary regression expectations

- [x] Assert PDF full-dimension RGB samples including zero-padded incomplete rows, alongside the existing soft-mask alpha assertion.
- [x] Build the three-entry DataSource array first, then store a noaccess procedure in its second slot.
- [x] Re-run focused render and VM regressions successfully (`render 2.692s`; `vm 2.769s`; both exit 0).
- **Status: TEST FIXTURES CORRECTED / VERIFIED.**
