# Increment 1392 — Name escape index overflow hardening

Date: 2026-12-20
Branch: `main`
Scope: prevent integer overflow in PostScript `#xx` name escape lookahead.

## Rationale

`decodeName` currently checks `i+2 >= len(src)` before reading the two hexadecimal digits following `#`. For a theoretical maximum-length slice, adding 2 to a near-maximum index can overflow signed `int`, making the bounds check incorrect before the subsequent indexing. A subtraction-based remaining-length check expresses the actual requirement and avoids overflow.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1392.1 | Audit name escape lookahead and related lexer/parser index arithmetic | [x] Completed — found one `i+2` lookahead in `decodeName`; no equivalent pattern in binary decoder or parser entry source. |
| 1392.2 | Replace additive lookahead with subtraction-based remaining-length check | [x] Completed — `decodeName` now checks `len(src)-i < 3` before reading the two escape digits; error behavior is unchanged. |
| 1392.3 | Review existing escape boundary tests and keep tests in `lexer/lexer_test.go` | [x] Completed — existing `TestDecodeNameRejectsIncompleteEscapes`, malformed-name tests, and exhaustive byte-value escape tests cover the behavior. No artificial huge allocation or duplicate test added. |
| 1392.4 | Run full CI, coverage, race, fuzz, and vet; repair failures | [ ] Pending — source commit `ec5a5cb` triggered CI #3547; it is queued and has no job result yet. |
| 1392.5 | Archive terminal CI result and close increment | [ ] Pending |

## Guardrails

- Work directly on `main`.
- Preserve exact error text and name decoding behavior.
- Keep tests grouped in `lexer/lexer_test.go`.
- Maintain 100% Lexer and Parser statement coverage.
- CI #3546 for source SHA `e2247e54ce80417711db994bc5311324e74b6dfd` is still pending; the next source push may supersede it.

## Implementation record

- Source commit: `ec5a5cb17fc9169daf34c9970b19655186362285` — `fix: avoid name escape index overflow`.
- Changed only the `decodeName` bounds predicate from additive lookahead (`i+2 >= len(src)`) to remaining-length validation (`len(src)-i < 3`). The loop invariant guarantees `0 <= i < len(src)`, so subtraction is safe.
- No test file changes; related tests remain grouped in `lexer/lexer_test.go`.
- CI #3547: https://github.com/jilieryuyi/go-PostScript/actions/runs/50598311856 — queued for source SHA `ec5a5cb`; no green result claimed.
- Earlier CI #3546 and #3544 remain pending/in progress on older source revisions; the newest source run is #3547.
