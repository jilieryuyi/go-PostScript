# Increment 533 — dictionary-stack lookup barriers and lower-scope updates

## Goal
Lock down lookup behavior across multiple dictionaries with different access modes. Verify that readable upper dictionaries that do not contain a key allow the search to continue, while ExecuteOnly/NoAccess upper dictionaries form an access barrier. Verify load, where, and store agree on that rule and preserve operands when blocked.

## Inspection findings
- `DictionaryStack.Lookup` and `DictionaryStack.Find` traverse from top to bottom.
- Both delegate each candidate lookup to `Dictionary.Get`; an access error is returned immediately rather than skipping an unreadable dictionary.
- `operatorLoad`, `operatorWhere`, and `operatorStore` share those lookup paths.
- A ReadOnly dictionary is readable, so a missing key there should not prevent a lower dictionary from being found; store should update the nearest lower definition if that is where the key exists.
- ExecuteOnly and NoAccess dictionaries are unreadable and should stop lookup with an error; no lower-scope fallback should bypass that access restriction.

## Checklist
- [ ] Verify load finds a key in a lower dictionary when the upper dictionary is ReadOnly and lacks the key.
- [ ] Verify where identifies the lower dictionary under the same ReadOnly/missing-key condition.
- [ ] Verify store updates the nearest lower definition under the same condition, without adding a shadow definition to the upper dictionary.
- [ ] Verify ExecuteOnly and NoAccess upper dictionaries block load, where, and store even when the lower dictionary contains the key.
- [ ] Verify every blocked operation preserves operand order/content and leaves both dictionaries unchanged.
- [ ] Keep regression tests in existing vm/vm_test.go; no new test files.
- [ ] Run gofmt, go test ./vm, and go test ./... if available; do not claim unrun tests passed.
- [ ] Check CI and archive actual run IDs/results; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly.
