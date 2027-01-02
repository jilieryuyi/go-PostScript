# Increment 2183 — Correct BOS recovery token expectation

## Failure
`TestTokenFileOperatorBOSUndefinedObjectTypesAreAtomic` recovered the trailing source byte `x` successfully, but the test expected a literal name.

## Diagnosis
The recovery source is the unescaped PostScript name `x`. Per PostScript token semantics, an unescaped name is executable and has `object.NameKind`; a literal name requires a leading slash (for example `/x`). The scanner correctly returned `NameKind`, value `x`, executable=true. This is a stale test expectation, not a production regression.

## Change
- Updated the existing assertion in `vm/vm_test.go` to expect `object.NameKind`, value `x`, and `Executable=true`.
- Kept the same test file and existing recovery scenario; no new test file.
- No production code changes.

## Progress
- [x] Verify the BOS framing fix remains present on main.
- [x] Correct the recovery-token assertion to match the unescaped source name.
- [ ] Run focused and full Go tests.
- Status: test correction committed; Go test execution pending. CI results intentionally ignored.
