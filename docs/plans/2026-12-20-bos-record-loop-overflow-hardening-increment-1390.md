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
| 1390.2 | Replace multiplication-based loop bound with division-based record count | [x] Completed — loop now reevaluates `i < minStringOffset/8` on each iteration, avoiding multiplication overflow while preserving the dynamically shrinking boundary as string/name offsets are discovered. |
| 1390.3 | Keep BOS tests consolidated and verify boundary/graph/fuzz coverage | [x] Completed — reviewed existing normal/extended headers, all four encodings, graph/cycle/range boundaries, string-data overlaps, recovery tests, and BOS fuzz targets; no artificial MaxInt allocation or redundant test added. |
| 1390.4 | Run gofmt, focused Lexer tests, full suite, race, fuzz, coverage, and vet | [ ] Pending — CI is authoritative; do not claim local execution. |
| 1390.5 | Archive CI result and close the increment | [ ] Pending — source commits `fb276c6` and `e2247e5` refine the overflow-safe dynamic loop; the first run is superseded by the correction. Follow the newest run to completion before closing. |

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

## Implementation record

- Source commit: `fb276c60431bd5f3c30a28ba33c16091a8107fbc` — `fix: avoid BOS record loop bound overflow`.
- The record loop now uses a division-derived upper bound. The subsequent `i*8` is safe because `i < floor(minStringOffset/8)` and `minStringOffset <= len(payload) <= MaxInt`.
- No test files were added; all BOS tests and fuzzers remain in `lexer/lexer_test.go`.
- Latest Actions list: #3545 pending/no conclusion SHA fb276c6; #3544 in_progress/no conclusion SHA 101c522; #3543 completed/cancelled SHA 1220ac6; #3542 completed/cancelled SHA 6771d71.
- CI remains unverified until the run for the new source SHA completes.

## Correction note

- Initial implementation `fb276c6` captured the initial record limit before the decoder discovered earlier string/name offsets. That would have stopped honoring the existing dynamic boundary. It was immediately corrected in `e2247e54ce80417711db994bc5311324e74b6dfd` to divide the *current* `minStringOffset` in each condition evaluation.
- The corrected expression avoids multiplication overflow and retains the original dynamic semantics. Existing string/name boundary tests exercise the shrinking boundary; no extra test file was added.
- Latest CI runs: #3546 pending/pending e2247e5; #3545 completed/cancelled fb276c6; #3544 in_progress/pending 101c522.
