# Increment 4427 — harden PDF endstream token boundaries

- **Status:** PARTIAL; implementation and regression tests committed, execution pending.
- The user reports `go test ./... -json -timeout=300s` passes on Increment 4426's base revision (`a040d49dd5f9d89b5104d85d1e9526ec7f88193a`).
- Hardened `validateStreamLength`:
  - Accept the PDF end-of-line forms CR, LF, and CRLF before `endstream`.
  - Require `endstream` to be a complete token followed by a PDF delimiter or the end of the object slice. A prefix such as `endstreamX` is rejected.
  - Apply the same token-boundary rule to the unfiltered EOL-inclusive compatibility form.
- Added regressions to `TestValidatePDFResourceObjectTypes` for a CR-only terminator and for trailing bytes attached directly to the `endstream` keyword.
- **Verification:** The full-suite pass is user-reported for the preceding revision. The new tests and implementation have not been executed locally; this environment has no usable GitHub DNS for cloning the repository.
- **Next:** run the focused PDF resource test and full suite. If green, continue auditing stream start delimiters and decoded Flate stream consumption/trailing data.
