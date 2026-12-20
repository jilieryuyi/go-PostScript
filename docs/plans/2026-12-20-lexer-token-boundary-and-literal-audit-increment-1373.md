# Increment 1373 — Lexer token-boundary and literal audit

Date: 2026-12-20
Branch: `main`
Pending CI: #3528 / run `50591252299`
Source SHA under validation: `3f835d465b4d2554d025c510df02049d4f6c154b`

## CI checkpoint

- Rechecked run #3528 and job `156105493117`: still `queued`, no start time, steps, or logs.
- Run metadata remains at `2026-12-20T06:28:22Z`; no replacement run supersedes the source SHA.
- No source commit was pushed because same-ref concurrency cancels an older queued run.

## Lexer audit

Read-only review of `lexer/lexer.go` and `lexer/binary.go`, including token dispatch, word/name scanning, literal strings, hexadecimal strings, ASCII85 strings, whitespace/comments, numeric syntax, opaque byte advancement, binary scalar tokens, homogeneous number arrays, and binary object sequence framing.

Verified implementation boundaries:

- `Next` dispatches all structural delimiters and routes binary introducers separately; unexpected closing delimiters and unassigned binary introducers are rejected.
- Word scanning separates booleans, decimal/radix numbers, numeric-looking overflow, and decoded names; malformed radix-looking words have a deliberate name fallback.
- Literal strings track nested parentheses, standard escapes, octal escapes, escaped line continuations, and CR/LF/CRLF handling.
- Hex strings ignore scanner whitespace, pad an odd final nibble, and reject invalid bytes with source positions.
- ASCII85 input is compacted using PostScript whitespace rules and validated for alphabet, tuple boundaries, zero shorthand, partial tuples, and 32-bit tuple overflow before decoding.
- Opaque advancement clamps lengths safely and tracks CRLF even when a payload boundary splits the pair.
- Binary token decoding uses explicit byte order and bounds checks before payload slicing; BOS parsing validates declared lengths and record/payload boundaries.

No concrete, reproducible defect was established by this static pass. No speculative source changes or extra test files were added. Existing lexer tests remain consolidated in `lexer/lexer_test.go`.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1373.1 | Recheck queued CI run and job metadata | [x] Complete |
| 1373.2 | Audit token dispatch, delimiters, words, names, and numeric classification | [x] Complete |
| 1373.3 | Audit string, hex, ASCII85, whitespace, and position handling | [x] Complete |
| 1373.4 | Audit binary scalar/array/BOS framing and opaque bounds handling | [x] Complete |
| 1373.5 | Archive findings and update cumulative plan/status/log | [x] Complete |
| 1373.6 | Obtain hosted-runner allocation and inspect completed #3528 | [ ] Blocked |
| 1373.7 | Fix only evidence-backed test/source failures in grouped module files | [ ] Pending |
| 1373.8 | Confirm all CI gates and 100.0% Lexer/Parser statement coverage | [ ] Pending |

## Guardrails

- Continue directly on `main`; do not create feature branches.
- Preserve module-level test grouping.
- Keep all CI gates and 100.0% Lexer/Parser statement coverage.
- Do not claim tests passed until the runner has executed the source revision.
