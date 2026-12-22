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
