# Increment 1397 — BOS semantic-error CRLF cursor recovery

Date: 2026-12-20
Branch: `main`

## Goal
Verify that when BOS object decoding fails semantically, the payload remains unconsumed and subsequent scanning treats a leading CRLF as one line break, preserving byte offsets and line/column positions.

## Audit
- `scanBinaryObjectSequence` decodes from a payload slice without advancing the Lexer cursor.
- It advances over the opaque payload only after successful decoding; on semantic failure, the cursor remains at the header boundary.
- Existing tests cover semantic-error recovery, normal/extended headers, four BOS encodings, CRLF header splits and payload recovery independently.
- A focused cross-product for a malformed payload beginning with CRLF followed by valid PostScript tokens was not found.

## Checklist
- [x] 1397.1 Add regression matrix for four encodings × normal/extended headers, with malformed payload beginning CRLF followed by integer and name.
- [x] 1397.2 Assert error cursor remains exactly at the header boundary.
- [x] 1397.3 Assert recovered token byte offsets and line/column positions, including single CRLF line advancement.
- [ ] 1397.4 Run targeted/full tests, race, fuzz, vet, gofmt and Lexer/Parser 100% statement coverage.
- [x] 1397.5 Reconcile CI: run 50601722932 cancelled by source push; replacement run 50601857331 queued (not a pass).
- [ ] 1397.6 Update this plan, DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md.

## Validation limits
CI run 50601857331 is queued; its test job has not started. No runtime result is claimed until local execution or a completed successful CI run provides evidence. Tests remain consolidated in `lexer/lexer_test.go`.
