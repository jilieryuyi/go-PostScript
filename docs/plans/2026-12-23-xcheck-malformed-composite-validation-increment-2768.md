# Increment 2768 — xcheck malformed composite payload validation

## Context

The `xcheck` operator reports the executable attribute for arrays and strings. Before this increment it trusted the `Executable` flag without validating the runtime payload. This allowed malformed ArrayKind/StringKind objects to be consumed and reported as booleans, unlike `rcheck`/`wcheck` which reject malformed composite payloads. A malformed VM object should produce an error without consuming its operand.

## Scope

- Validate ArrayKind payloads as non-nil `*object.Array` and StringKind payloads as non-nil `*object.String` in `operatorXCheck`.
- Preserve executable-flag semantics and access-mode independence for valid arrays/strings.
- Add regression cases for wrong and nil array/string payloads.
- Assert errors preserve the original operand stack.
- Reuse `vm/vm_test.go`; no new test file.
- Commit directly to `main`; ignore CI; do not rerun the user's previous full-suite pass because it predates these changes.

## Status

- [x] Audited `operatorXCheck` against the malformed-payload checks in `operatorRCheck`/`operatorWCheck`.
- [x] Added runtime payload validation for executable arrays and strings.
- [x] Added atomicity tests for wrong-type and nil array/string payloads.
- [x] Reused the existing VM test file.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.
- Production commit: `61f3c37c9afd64e68ca10917497ee3ff92106a32`.
- Test commit: `7c984a2ca2bf3335f8b820f8d29dad51ac122c79`.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commit to `main`; no new test file; preserve existing valid-object semantics; ignore CI.
