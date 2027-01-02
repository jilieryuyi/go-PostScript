## Increment 5267 — validate PDF color operands against built-in color spaces

- [x] Track independent stroking and nonstroking color-space selections from the PDF defaults (DeviceGray).
- [x] Resolve fixed component arity for DeviceGray, DeviceRGB, and DeviceCMYK after CS/cs.
- [x] Validate SC/sc and SCN/scn component counts when the selected space is a built-in device space.
- [x] Reject Pattern operands with non-Pattern built-in spaces and require a pattern resource name when the selected space is the built-in Pattern space.
- [x] Save and restore both color-space selections with q/Q graphics-state nesting.
- [x] Add integration-level content-stream validation cases for built-in arity, independent stroking/nonstroking spaces, Pattern forms, unknown named spaces, and q/Q restoration.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: BUILT-IN COLOR-SPACE VALIDATION IMPLEMENTED / LOCAL VALIDATION PENDING.** GitHub source editing was used; no local Go command results are available and no pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext and pdfBuiltinColorSpaceComponentCount; render/render_test.go, TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Boundary:** Resource names other than the built-in device spaces and /Pattern remain unresolved by this token-level validator. Their component arity and Pattern base-space rules require page-local /Resources /ColorSpace resolution; Indexed, Separation, DeviceN, and resource-backed Pattern validation are not marked complete.
- **Next:** Parse each generated page's /Resources /ColorSpace dictionary, resolve named aliases and array color-space definitions, then validate SC/sc/SCN/scn against the resolved color-space model.

