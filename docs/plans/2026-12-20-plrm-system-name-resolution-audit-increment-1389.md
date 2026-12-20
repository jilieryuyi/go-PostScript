# Increment 1389 — PLRM system-name table and resolver contract audit

Date: 2026-12-20
Branch: `main`
Scope: Appendix F system-name index mapping, encoded name token semantics, custom resolver callbacks, resolver failures, and Binary Object Sequence system-name references.

## Goals

1. Verify the complete assigned index ranges and reserved gap in the PLRM system-name table.
2. Verify canonical mappings at both range boundaries and representative interior indices.
3. Verify literal/executable encoded-name token semantics and unsigned 32-bit BOS references.
4. Verify custom resolver callback invocation order, repeated references, misses, and panic containment.
5. Strengthen weak failure assertions without creating another test file.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1389.1 | Audit Appendix F table construction and assigned ranges | [x] Completed — indices 0–225 and 256–480 are populated from the two canonical token lists; 226–255 are intentionally unassigned. |
| 1389.2 | Audit table boundary and exhaustive range tests | [x] Completed — tests cover selected canonical indices, every assigned/unassigned index in 0–480, and out-of-range uint32 values. |
| 1389.3 | Audit direct encoded-name and BOS system-name semantics | [x] Completed — tests cover literal/executable forms, preserved unresolved uint32 indices, high-bit indices, and all four BOS encodings. |
| 1389.4 | Audit resolver callbacks, repeated calls, misses, and panic behavior | [x] Completed — tests cover nil function adapters, callback invocation, per-object resolution, stop-on-miss, and panic-to-LexError conversion. |
| 1389.5 | Identify focused test gaps in resolver failure contract | [x] Completed — the nil-resolver regression only asserted that some error occurred; it did not assert `*LexError`, token position, or diagnostic. |
| 1389.6 | Strengthen nil-resolver regression in the existing Lexer test file | [x] Completed — both literal and executable encoded-name forms now assert `*LexError`, token-start position, and the exact undefined-index diagnostic in `lexer/lexer_test.go`. |
| 1389.7 | Validate full source suite, coverage, race, fuzz, and vet through CI | [ ] Pending — run #3544 (ID `50598013912`) is queued for source SHA `101c52233665d446aae3cbf3fc5c9d38e5b9ec5b`; #3543 was cancelled by the newer source push. |

## Implementation constraints

- Work directly on `main`.
- Keep all resolver tests in `lexer/lexer_test.go`.
- Do not alter the Appendix F mapping absent an independently verified specification mismatch.
- Do not cache resolver results: each encoded object is resolved per occurrence.
- Preserve full uint32 system-name indices; do not narrow or sign-extend them.
- Keep the 100% statement-coverage gate intact.

## CI dependency

- Superseded run #3543: https://github.com/jilieryuyi/go-PostScript/actions/runs/50597762032 — cancelled when the next source commit was pushed.
- Current run #3544: https://github.com/jilieryuyi/go-PostScript/actions/runs/50598013912
- Current source SHA: `101c52233665d446aae3cbf3fc5c9d38e5b9ec5b`
- Latest observed status: queued. No green result is claimed.
