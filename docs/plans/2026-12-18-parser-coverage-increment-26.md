# Lexer token-span fuzz coverage increment 26 — 2026-12-18

> Target branch: `main`
> Scope: scanner progress, token source-span fidelity, and stable EOF behavior under arbitrary byte input.
> Test organization: add one fuzz target to the existing `lexer/lexer_test.go`; no additional test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L26-01 | Audit scanner advancement and token source-span contract | Completed (static) | Confirm token text is sliced from the original source and EOF is stable |
| L26-02 | Add deterministic fuzz seeds spanning text, comments, strings, and binary introducers | Completed (code added) | Seed corpus includes valid, malformed, and mixed-byte inputs |
| L26-03 | Assert monotonic in-bounds spans and exact token text | Completed (code added) | Every emitted non-EOF token advances and matches its source byte span |
| L26-04 | Assert EOF is at input end and repeatable | Completed (code added) | Repeated EOF calls return the same position |
| L26-05 | Keep Lexer tests consolidated | Completed | Fuzz target remains in `lexer/lexer_test.go` |
| L26-06 | Execute Lexer tests and fuzz campaign; generate coverprofile | Not completed | Requires a functioning Go runner |
| L26-07 | Archive plan and rolling records | Completed | Increment is recorded in project docs |

## Change

Added `FuzzLexerTokenSpansAreMonotonicAndLossless` to the existing Lexer test file. It checks:
- token spans never move backward or exceed source bounds;
- every non-EOF token consumes at least one source byte;
- `Token.Text` exactly matches the original source slice;
- EOF is positioned at the end of input and remains stable on repeated calls;
- arbitrary input terminates within a source-length-based upper bound, or returns a lexical error.

Seed inputs cover ordinary names/numbers, nested composites and strings, comments and line endings, hex and ASCII85 strings, binary token introducers, and mixed control/high bytes.

No production code changed and no extra test file was created.

## Verification boundary

The fuzz target and seed corpus are committed, but no Go execution is implied. Normal Lexer / Parser tests, a fuzz campaign, Race, Vet, and coverprofiles remain pending. 100% Lexer / Parser statement coverage remains unmeasured and unaccepted.

### Increment 26 runner check

- Go CI #1411 (Run `50252217163`) and Runner Diagnostic #759 (Run `50252217166`) both failed with no job steps and no job logs (`steps=null`, `logs_url=null`).
- No checkout, Go setup, unit test, fuzz seed, fuzz campaign, or coverage command is evidenced. This is a runner startup failure, not a source test result.
- No retry was issued for these no-step jobs. L26-06 remains pending.
