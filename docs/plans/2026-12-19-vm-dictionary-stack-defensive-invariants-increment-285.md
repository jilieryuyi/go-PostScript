# Increment 285 — dictionary stack defensive invariants

## Goal
Make dictionary-stack APIs and inspection operators return deterministic errors for malformed internal state instead of panicking, while preserving valid PostScript lookup and stack behavior.

## Audit findings
- DictionaryStack.Lookup and Find dereference entries without checking for nil.
- operatorCountDictStack dereferences its context and operand stack without validation.
- operatorDictStack checks the dictionary stack but assumes a non-nil context and operand stack.
- The comment for InitializeDictionaries was accidentally left immediately above permanentDictionaryDepth when the helper was inserted in Increment 284; restore correct documentation placement.

## Scope
- Add a reusable DictionaryStack validation path for nil stack entries, and use it in Lookup and Find.
- Validate stack/context dependencies in countdictstack and dictstack before reading or mutating operands.
- Ensure malformed-stack failures preserve operand state and destination arrays.
- Repair the misplaced Go doc comment.
- Add focused tests to existing vm/vm_test.go only.

## Checklist
- [x] Audit dictionary stack and operator nil/malformed-state handling.
- [ ] Implement dictionary-stack entry validation.
- [ ] Harden Lookup and Find against nil entries.
- [ ] Harden countdictstack and dictstack preconditions.
- [ ] Restore InitializeDictionaries documentation placement.
- [ ] Add regression tests for nil entries and incomplete contexts.
- [ ] Archive status and development log.
- [ ] Run gofmt, focused VM tests, and go test ./... if execution environment permits; report only actual results.
- [ ] Inspect CI job steps; infrastructure failure remains non-blocking.

## Validation policy
No passing tests are claimed without actual execution output. Tests stay grouped in vm/vm_test.go.
