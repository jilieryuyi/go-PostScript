# Increment 4431 — make PDF fixture revision mismatches diagnosable

- **Status:** DIAGNOSTIC HARDENING COMMITTED; runtime verification pending.
- Rechecked the user's latest failure against GitHub `main`. The reported failed search string for object 7 omits `/SMask 8 0 R`, while the current main-branch regression includes that entry in both the expected and replacement strings.
- Confirmed the current `main` HEAD before this increment was `6e79aad7423b7975155dfd4ec1e3efdc92ea703f`; the source at that revision already contains the corrected object-scoped RGB mutation.
- Hardened the `mutateObject` test helper:
  - Verify that the xref-derived byte extent begins with the expected indirect-object header (for example, `7 0 obj`), so stale or incorrect offsets fail with a direct diagnostic.
  - When a mutation target is absent, report the selected byte extent, a bounded escaped prefix of the actual object, and whether the expected soft-mask reference is present.
- No production PDF parsing, decoding, or validation behavior was changed. The reported failure occurs in test-fixture mutation before the PDF validator is invoked.
- **Validation:** Go tests were not run in this environment. The user-reported failure text is inconsistent with the current main source and strongly indicates the tested checkout did not include the Increment 4430 fixture correction. Sync to the latest `main`, then run:
  ```sh
  go test ./render -run '^TestValidatePDFResourceObjectTypes$' -count=1
  go test ./... -json -timeout=300s
  ```
- **Commit:** `d7848e8a554d05ca8b2f4a997dd7a4a5f43bc95b`.
- **Next:** validate the object-scoped RGB and soft-mask trailing-data regressions on the updated checkout; only then continue the PDF Flate decoder audit.
