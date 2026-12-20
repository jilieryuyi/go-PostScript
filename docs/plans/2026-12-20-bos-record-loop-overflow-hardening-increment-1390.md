# Increment 1390 — BOS object-record loop overflow hardening

Date: 2026-12-20
Branch: `main`
Scope: integer-safe iteration over the BOS object-record region.

## Rationale

`decodeBinaryObjectSequence` currently bounds its record loop with `(i+1)*8 <= minStringOffset`. The loop's intended maximum record index is bounded by the payload length, but on a theoretical near-`MaxInt` slice the *next* loop-condition evaluation can overflow `(i+1)*8` after the final complete record. A negative wrapped value would satisfy the `<=` comparison and could lead to an invalid slice access. This is avoidable without allocating large buffers or changing accepted input semantics.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1390.1 | Audit BOS record-region loop arithmetic and payload bounds | [x] Completed — identified multiplication in the loop condition as avoidable signed-int overflow at the theoretical maximum slice length. |
| 1390.2 | Replace multiplication-based loop bound with division-based record count | [ ] Pending — iterate while `i < minStringOffset/8`; retain `recordStart := i*8` where the bound proves multiplication safe. |
| 1390.3 | Keep BOS tests consolidated and verify boundary/graph/fuzz coverage | [ ] Pending — extend the existing `lexer/lexer_test.go` only if a meaningful regression case is available; do not allocate impractical near-MaxInt buffers. |
| 1390.4 | Run gofmt, focused Lexer tests, full suite, race, fuzz, coverage, and vet | [ ] Pending — CI is authoritative; do not claim local execution. |
| 1390.5 | Archive CI result and close the increment | [ ] Pending — current CI #3544 is queued for source SHA `101c52233665d446aae3cbf3fc5c9d38e5b9ec5b`. |

## Guardrails

- Work directly on `main`.
- Keep related tests in `lexer/lexer_test.go`.
- Preserve valid BOS layouts, including unaligned character-data starts, shared payloads, and cyclic array-reference descriptors.
- No changes to array-reference semantics or object graph representation.
- Maintain the 100% statement-coverage gate.

## CI dependency

- Current run #3544: https://github.com/jilieryuyi/go-PostScript/actions/runs/50598013912
- Source SHA: `101c52233665d446aae3cbf3fc5c9d38e5b9ec5b`
- Latest observed state before this increment: queued. A new source push may cancel it; the newer run must then be followed through to completion.
