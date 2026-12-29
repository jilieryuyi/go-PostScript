## Increment 5358 — inaccessible and undersized ImageType 1 sources

- [x] Add a too-short component string case and assert `rangecheck`.
- [x] Add a `noaccess` component procedure case and assert `invalidaccess`.
- [x] Reuse the malformed-source test's no-image-operation atomicity assertion.
- [ ] Run the focused VM regression on this exact revision.
- **Status: REGRESSION ADDED / LOCAL VALIDATION PENDING.**
