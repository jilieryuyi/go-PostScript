## Increment 5268 — resolve page-local built-in PDF color-space aliases

- [x] Parse the page's direct /Resources /ColorSpace dictionary during PDF resource-object validation.
- [x] Resolve name-valued aliases to /DeviceGray, /DeviceRGB, and /DeviceCMYK.
- [x] Decode escaped PDF resource names and reject duplicate aliases, malformed names, missing values, and unsupported value forms.
- [x] Pass the page-local alias map into content-stream validation so CS/cs selection resolves to the effective built-in color space.
- [x] Enforce SC/sc component counts through resolved aliases while keeping stroking and nonstroking selections independent.
- [x] Add focused parser tests and content-operator tests for valid aliases, wrong component counts, undefined aliases, comments, escaped names, duplicates, and unsupported forms.
- [ ] Run gofmt, focused render tests, go test ./... -json -timeout=300s, and go vet ./... locally with Go 1.26.
- **Status: NAME-VALUED BUILT-IN ALIASES IMPLEMENTED / LOCAL VALIDATION PENDING.** No local Go command results are available; no formatting, test, or vet pass is claimed.
- **Code:** render/pdf.go, parsePDFColorSpaceResourceDictionaryContext and validatePDFResourceObjectTypesContext; render/render_test.go, TestParsePDFColorSpaceResourceDictionary and TestValidatePDFContentColorSpaceResourceAliases.
- **Boundary:** This increment supports only direct name-valued aliases to the three built-in device color spaces. Indexed, Separation, DeviceN, CalRGB/CalGray/Lab, ICCBased, Pattern-with-base-space, and indirect color-space array objects remain unsupported and are not marked complete. A ColorSpace entry using an unsupported array or indirect form is rejected rather than guessed.
- **Next:** Add a bounded PDF array-value parser and a typed color-space model, then implement Indexed and Separation definitions with strict parameter validation before expanding to DeviceN and Pattern.

