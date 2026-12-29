## Increment 5364 — planar EOF before the first complete row

- [x] Add a DeviceRGB ImageType 1 regression with two string-backed planes and one procedure-backed plane that immediately returns an empty string.
- [x] Verify no partial samples are interleaved, all destination pixels remain transparent, and the operation snapshot retains the original 2×2 bounds.
- [ ] Run the focused VM regression on the latest main revision.
- **Status: REGRESSION ADDED / LOCAL VALIDATION PENDING.**
