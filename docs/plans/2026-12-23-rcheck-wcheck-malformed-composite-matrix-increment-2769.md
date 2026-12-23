# Increment 2769 — rcheck/wcheck malformed composite payload matrix

## Goal

Make existing malformed-object guarantees for rcheck and wcheck explicit across all composite runtime payload types.

## Scope and findings

- Production operators already validate ArrayKind, StringKind, DictionaryKind, and FileKind against matching non-nil runtime pointers.
- Existing regression coverage only exercised a malformed array payload, leaving other type branches and nil-pointer cases without direct matrix coverage.
- No production behavior change is needed; this increment closes the test gap.

## Changes

- [x] Add wrong-type and nil-payload cases for arrays, strings, dictionaries, and files.
- [x] Run every case through both rcheck and wcheck.
- [x] Assert each malformed input returns an error and preserves the complete operand stack.
- [x] Reuse vm/vm_test.go without creating a new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun a test the user has already run.
- Test commit: 79337d00d8a81c6681449bbc4ac408349602152d.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; no CI work.