# Increment 1391 — Binary payload arithmetic and narrowing audit

Date: 2026-12-20
Branch: `main`
Scope: prove bounds for binary scalar, homogeneous-array, and BOS payload arithmetic; retain consolidated lexer tests.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1391.1 | Audit homogeneous numeric-array count/size multiplication and slicing | [x] Completed — `size` is selected only as 2 or 4; `count <= remaining/size` proves `count*size`, `off+count*size`, and each `i*size` slice boundary fit the available input. Zero count is safe because size is never zero. |
| 1391.2 | Audit scalar string lengths and binary read cursor arithmetic | [x] Completed — string lengths are bounded by one- or two-byte metadata; `read` checks remaining input before slicing, and `advanceOpaque` clamps before adding. |
| 1391.3 | Audit BOS uint32/uint16 offsets, host-int conversions, and array-reference range arithmetic | [x] Completed — extended total size is compared as uint64 against input length before narrowing; character-data ranges use subtraction-based bounds; offsets are narrowed only after range validation; array-reference calculations use bounded uint64 values. |
| 1391.4 | Compare existing boundary, truncation, recovery, and fuzz tests; add tests only for a real uncovered case | [x] Completed — existing `lexer/lexer_test.go` already covers scalar truncation, homogeneous-array representation/count/truncation boundaries, BOS exact-end and extreme fields, reference graphs/cycles, cursor recovery, and fuzz seeds. No genuine uncovered case found; no redundant test added. |
| 1391.5 | Record conclusions and CI status | [x] Completed — arithmetic audit found no additional production defect. Latest source CI #3546 remains pending; Increment 1390 remains open until its run reaches a terminal result. |

## Guardrails

- Work directly on `main`.
- Keep binary lexer tests in `lexer/lexer_test.go`; do not proliferate files.
- Do not introduce defensive branches for mathematically unreachable states solely to inflate coverage.
- Preserve valid input semantics and the 100% Lexer/Parser statement-coverage gate.
- CI run #3546 for source SHA `e2247e54ce80417711db994bc5311324e74b6dfd` is pending; do not claim it passed.

## Audit evidence

- `lexer/binary.go`: homogeneous array representation always sets `size` to 2 or 4; division-based preflight bounds the multiplication and payload slice.
- `binaryPayloadRangeFits` avoids `offset+length` overflow by checking `length <= payloadLength-offset` after validating the offset.
- Extended BOS sequence length is validated as uint64 before conversion to host `int`; name/string offsets are narrowed only after the payload-range check.
- Array reference offsets are divided by 8 before host-int conversion; end and byte-start calculations use uint64 and are bounded by the 32-bit encoded offset plus 16-bit length.
- Relevant tests remain grouped in `lexer/lexer_test.go`; no new test file or production change was justified.
- CI #3546: https://github.com/jilieryuyi/go-PostScript/actions/runs/50598137920 — latest observed state pending, no conclusion.
