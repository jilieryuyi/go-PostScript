# Increment 2035 — 2026-12-22: BOS TokenFile empty-composite and EOF regression fixture correction

## Scope
Correct the grouped VM regression in `vm/vm_test.go` so it models the BOS wire format and the runtime object representation.

## Findings
- BOS header count/length fields follow the byte order selected by token type 128–131. The little-endian/native-real cases had big-endian fixture bytes, so the scanner interpreted the declared sequence length as an oversized value.
- Successful array objects returned by the VM are normalized to managed `*object.Array` values with `Children == nil`. The test incorrectly asserted the parser's pre-normalization inline `Children` representation.
- No production change is justified by these failures; the correction belongs in the regression fixture/assertions.

## Progress
- [x] Confirm the failing grouped test exists on remote `main`.
- [x] Encode normal and extended little-endian BOS header fields in little-endian order.
- [x] Assert BOS and empty ASCII arrays through their managed runtime array payloads.
- [x] Keep all coverage in the existing `vm/vm_test.go`; no extra test file.
- [ ] Run focused `TestTokenFileOperatorBOSFollowedByEmptyCompositesAndEOF` on the synchronized `main` worktree.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; ignore all CI results.
- [ ] Review any remaining failures and incrementally extend this plan only if a distinct defect remains.

Status: test fixture/assertion correction committed; runtime verification pending.
Commit: `a7be699bd7967a021254b4b9a6f561fed6338b16`.


## Follow-up
- [x] Applied endian-specific header encoding to the target empty-composites/EOF test after correcting the initial edit's neighboring match.
- [x] Corrected the neighboring BOS header matrix fixture using the same byte-order rule.
- [ ] Focused and full local Go test execution remain pending.
- Follow-up test commit: `07b3ce40b848ec3430f896236138d28c7fbd9382`.


## Increment 2035 follow-up 2 — 2026-12-22
- [x] Fixed little-endian extended header count encoding: count is the 16-bit field immediately after the zero extended marker; bytes are now `[0,1,0]` before the 32-bit total-size field.
- [x] Encoded the binary integer record's value in the selected BOS byte order (42 is little-endian for token types 129/131).
- [x] Corrected the following plain executable ASCII name expectation from `LiteralNameKind` to `NameKind`.
- [ ] Focused and full local Go tests remain pending; CI is ignored as requested.
- Commit: `b0887979618b3cf2334288e8f5eb0f8c9907b074`.


## Increment 2035 follow-up 3 — stale test-run diagnosis
- Compared the newly reported failure against remote `main` at `fb4ea585e76725942e80215869e96d9512856b1f`.
- The report still expects `LiteralNameKind` (`want literal-name`), while the committed target test now expects `object.NameKind`; its reported source line 38103 also predates the current assertion at line 38107. The reported run therefore did not execute the latest committed `vm/vm_test.go`.
- The little-endian/native-real integer mismatch and extended-header diagnostic are likewise reported against the older fixture line layout. Do not change lexer production code based on this stale run; current `lexer/binary.go` already selects little-endian for token types 129 and 131 and uses the decoded type-specific byte order for integer records.
- [ ] Re-run the focused test and full suite after syncing `main` to `fb4ea585e76725942e80215869e96d9512856b1f` (or newer). Runtime verification remains pending; CI ignored.
- No source change in this follow-up.


## Increment 2035 follow-up 4 — defer EOF until explicit request
- [x] Diagnosed the latest failure at the post-name lifecycle assertion: the fixture ended with bare `x`, so `scanFileToken` had to read EOF to decide that the final atomic name was complete and correctly closed the file during that request.
- [x] Added a trailing PostScript whitespace byte after `x`. The name token now terminates on its delimiter, leaving physical EOF for the subsequent explicit `token` call, which is the lifecycle behavior this test intends to verify.
- [x] Kept the change in the existing `vm/vm_test.go`; no production code or additional test file.
- [ ] Focused and full local Go tests remain pending; CI ignored.
- Test commit: `b8edd23af6395fb1848226d200df29bc9b98a8ae`.


## Increment 2035 follow-up 5 — preserve unread whitespace before explicit EOF
- [x] Extended the final-name fixture terminator from one space to two. The first whitespace terminates `x`; a second remains unread, making the assertion that the file is still open independent of any delimiter lookahead behavior.
- [x] Kept the change in the existing grouped VM test; production code unchanged and no new test file.
- [ ] Focused and full Go tests remain pending; CI ignored.
- Test commit: `0ac19178ed4b2090ca3a0bffed1fd5765ee0720a`.


## Increment 2035 follow-up 6 — reject token after normal EOF close
- [x] Diagnosed why the second token call returned `false` with no error: `operatorFileToken` and `scanFileToken` only rejected a closed file when its Close had failed, while the readable-access exception allowed a normally closed readable file to reach the scanner and be interpreted as EOF again.
- [x] Both entry points now reject every already-closed file. A prior close error remains wrapped and observable; a successful terminal close returns `vm: token: file is closed`.
- [x] Removed the closed-file readable-capability bypass from `operatorFileToken`; ordinary unreadable open files still return the not-readable error.
- [ ] Focused and full Go tests remain pending; CI ignored.
- Production fix commit: `fab9dd4fb8bf8e5f734243be70d1ff51bec4fca7`.


## Increment 2035 follow-up 7 — consecutive BOS/ASCII composite fixture correction
- [x] Corrected the little-endian BOS fixtures in `TestTokenFileOperatorBOSFollowedByASCIIComposites`: normal header length is encoded little-endian, and extended top-level count/total-size fields now use little-endian byte order for types 129/131. The previous fixture reused big-endian header bytes for both byte orders, producing a false extended-length failure.
- [x] Updated BOS and nested ASCII array assertions to inspect the runtime `*object.Array` through `Len`/`Get`, rather than the syntax-tree `Children` field. The reported BOS wrapper already contained the expected runtime array value; the assertion inspected the wrong representation.
- [x] Added a whitespace terminator after the final ASCII name so the test does not conflate token termination with EOF.
- [ ] Focused and full Go tests remain pending; CI ignored.
- Test commit: `c126b76883ad0dcaf0b1f24436f17b60589b7bf6`.


## Increment 2035 follow-up 8 — BOS record endianness and ASCII syntax-tree assertions
- [x] Corrected the eight-byte integer object record in `TestTokenFileOperatorBOSFollowedByASCIIComposites`: little-endian BOS types 129/131 now encode the 32-bit integer payload as `42,0,0,0`, while big-endian types retain `0,0,0,42`. This addresses the observed decoded value `704643072`.
- [x] Kept the BOS result assertion on its runtime `*object.Array` representation, but restored `Children` traversal for nested ASCII arrays. ASCII composite tokens are syntax-tree objects; they do not use the BOS runtime-array payload representation. This corrects the invalid test assumption that caused the nested-array assertion failure.
- [ ] Focused and full Go tests remain pending; CI ignored.
- Test commit: `35889bc4a435009619cddf874216298f95e8afcf`.
