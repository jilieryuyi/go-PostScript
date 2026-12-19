# Increment 532 — dictionary access metadata and dictionary-stack boundaries

## Goal
Verify dictionary access behavior across begin, lookup, known, maxlength, and post-begin permission tightening. Preserve established metadata-query behavior while ensuring content operations honor dictionary readability.

## Inspection findings
- Dictionary.Get rejects ExecuteOnly and NoAccess; operatorKnown delegates to Get and therefore rejects both.
- operatorBegin currently accepts ReadWrite/ReadOnly dictionaries and rejects ExecuteOnly/NoAccess.
- operatorMaxLength reads dictionary capacity without checking access, analogous to the existing tested rule that array length metadata remains available when content is not readable.
- Dictionary-stack lookup delegates to Dictionary.Get, so tightening a dictionary after begin should affect subsequent name lookup without requiring it to be removed from the stack.

## Checklist
- [ ] Verify maxlength remains available for ExecuteOnly and NoAccess dictionaries, without mutating dictionary contents.
- [ ] Verify known rejects ExecuteOnly and NoAccess dictionaries and preserves operands on failure.
- [ ] Verify begin accepts ReadOnly dictionaries and rejects ExecuteOnly/NoAccess without consuming operands or changing stack depth.
- [ ] Verify a dictionary already on the dictionary stack becomes unreadable to lookup after its access is tightened to ExecuteOnly/NoAccess.
- [ ] Verify restoring permissions is rejected and stack structure remains stable after failed lookup.
- [ ] Keep tests in existing vm/vm_test.go; do not add test files.
- [ ] Run gofmt, go test ./vm, and go test ./... if available; do not claim unrun tests passed.
- [ ] Check CI and archive actual results; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.
