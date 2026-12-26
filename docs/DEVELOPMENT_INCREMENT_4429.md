# Increment 4429 — extend Flate trailing-data coverage to soft masks

- **Status:** PARTIAL; regression committed, execution pending.
- The user reports `go test ./... -json -timeout=300s` passes on Increment 4428 base revision (`4d44d60332bc3d46ffe25aca658a4878bc55eedd`).
- Added a matching regression for the PDF soft-mask image object (object 8): append a byte after the complete zlib member, update the declared `/Length`, and require resource validation to reject the payload.
- This complements the Increment 4428 RGB image case and exercises the same strict decoder through the alpha/soft-mask validation path.
- No production logic changed in this increment.
- **Verification:** Full suite pass is user-reported for the preceding revision. New soft-mask regression has not been executed here.
- **Next:** run focused PDF resource validation and the full suite; then inspect stream EOL parsing and decoded image/soft-mask sample-size limits.
