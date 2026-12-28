## Increment 5266 — validate variable-arity PDF color operators

- [x] Validate SC/sc operands as one or more numeric color components without assuming a fixed component count; the active color space determines the required count.
- [x] Validate SCN/scn operands as one or more numeric components with an optional trailing pattern resource name, including pattern-only selection.
- [x] Reject empty component lists, nonnumeric SC/sc operands, misplaced pattern names, and malformed trailing names.
- [x] Add PDF-builder regression cases in the existing render integration test file for valid and invalid SC/sc/SCN/scn forms.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.** GitHub source editing was used; this session has no attached local checkout or Go execution result. No test, formatting, or vet pass is claimed.
- **Code:** render/pdf.go, validatePDFContentObjectNestingContext; render/render_test.go, TestBuildVectorPagesPDFRejectsUnbalancedContentObjects.
- **Boundary:** The validator checks operand shape, not the component count dictated by a page's resolved color-space resource. Resource-aware color-space arity validation remains a separate follow-up.
- **Next:** Resolve page-local /ColorSpace resources for CS/cs and validate SC/sc/SCN/scn component arity against DeviceGray, DeviceRGB, DeviceCMYK, Indexed, Separation, DeviceN, and Pattern spaces where supported.

