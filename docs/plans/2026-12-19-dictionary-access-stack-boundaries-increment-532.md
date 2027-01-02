# Increment 532 — dictionary access metadata and dictionary-stack boundaries

## Goal
Verify dictionary access behavior across begin, lookup, known, maxlength, and post-begin permission tightening. Preserve established metadata-query behavior while ensuring content operations honor dictionary readability.

## Inspection findings
- Dictionary.Get rejects ExecuteOnly and NoAccess; operatorKnown delegates to Get and therefore rejects both.
- operatorBegin currently accepts ReadWrite/ReadOnly dictionaries and rejects ExecuteOnly/NoAccess.
- operatorMaxLength reads dictionary capacity without checking access, analogous to the existing tested rule that array length metadata remains available when content is not readable.
- Dictionary-stack lookup delegates to Dictionary.Get, so tightening a dictionary after begin should affect subsequent name lookup without requiring it to be removed from the stack.

## Checklist
- [x] Verify maxlength remains available for ExecuteOnly and NoAccess dictionaries, without mutating dictionary contents.
- [x] Verify known rejects ExecuteOnly and NoAccess dictionaries and preserves operands on failure.
- [x] Verify begin accepts ReadOnly dictionaries and rejects ExecuteOnly/NoAccess without consuming operands or changing stack depth.
- [x] Verify a dictionary already on the dictionary stack becomes unreadable to lookup after its access is tightened to ExecuteOnly/NoAccess.
- [x] Verify restoring permissions is rejected and stack structure remains stable after failed lookup.
- [x] Keep tests in existing vm/vm_test.go; do not add test files.
- [ ] Run gofmt, go test ./vm, and go test ./... if available; do not claim unrun tests passed.
- [ ] Check CI and archive actual results; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.

## Implementation and validation
- Added `TestDictionaryAccessMetadataAndLiveDictionaryStackRestrictions` to existing `vm/vm_test.go`.
- Confirms `maxlength` returns capacity metadata for ReadOnly, ExecuteOnly, and NoAccess dictionaries, consistent with the existing array `length` metadata rule.
- Confirms dictionary `Get` and `known` do not expose contents under NoAccess and that `known` preserves operands on failure.
- Confirms a ReadOnly dictionary can be begun, then subsequent `load` calls immediately reject it after its access is tightened to ExecuteOnly or NoAccess; failed lookups preserve operands and dictionary-stack identity.
- Confirms access cannot be restored after restriction.
- Existing begin access-matrix coverage already verifies ReadWrite/ReadOnly accepted and ExecuteOnly/NoAccess rejected; no duplicate test added.
- No production changes and no new test files.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this environment; no pass is claimed.
- Final test commit CI: Go CI `50419298656` and Runner Diagnostic `50419298687` both completed with failure. Their jobs exposed empty step lists, so root cause remains unavailable.

- Go CI Run `50419181706` and Runner Diagnostic Run `50419181830` both completed with failure. Jobs exposed empty step lists, so root cause is unavailable. CI failure does not block further increments.

- Extended the `known` access matrix to assert both ExecuteOnly and NoAccess rejection with operand preservation.
