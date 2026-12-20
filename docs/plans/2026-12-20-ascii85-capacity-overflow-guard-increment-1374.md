# Increment 1374 — ASCII85 decoded-capacity integer overflow guard

Date: 2026-12-20
Branch: `main`
Baseline source: `4c765f1db5360958e6ffaef8ceffd45d3c68f146`
Implementation commits: `a01c874f28cadc147962246f8f3453943c852007`, `f1925aacfcdea35531a21bdddf8f417ec9ca2f0d`, `acaf4a54f8a366402852b70e8e71096fda6029ea`, `a76429fd40652b321642b7394dfb0f293c955d4a`

## Finding and rationale

Increment 1373 corrected the ASCII85 output estimate for each `z` zero shorthand. The resulting expression still performed unchecked `int` arithmetic. On 32-bit targets, a sufficiently large but representable input could overflow the capacity calculation before allocation. The decoder now rejects an unrepresentable estimate with a positioned lexical error.

## Implementation

- Added `ascii85DecodedCapacity`, using division-first arithmetic and explicit MaxInt checks.
- Added `validateASCII85DecodedCapacity` to convert invalid estimates into a positioned `LexError`.
- Decoder allocation now uses the checked capacity.
- Added synthetic MaxInt boundary tests and a positioned-error assertion; tests do not allocate huge buffers.
- Kept all tests in existing `lexer/lexer_test.go`; no new test file.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1374.1 | Confirm ASCII85 capacity arithmetic and define architecture-independent overflow boundaries | [x] Complete |
| 1374.2 | Add a checked capacity helper using division-first arithmetic and MaxInt bounds | [x] Complete |
| 1374.3 | Return a positioned LexError when decoded capacity cannot be represented | [x] Complete |
| 1374.4 | Add synthetic boundary tests without allocating huge buffers | [x] Complete |
| 1374.5 | Keep tests in existing `lexer/lexer_test.go`; do not create a new test file | [x] Complete |
| 1374.6 | Run full CI and inspect tests, gofmt, both 100.0% coverage gates, Race, all Fuzz jobs and Vet | [ ] Pending — latest source push should trigger CI; prior intermediate runs were cancelled by subsequent pushes |

## Guardrails

- Work directly on `main`; no feature branches.
- Preserve Lexer and Parser statement coverage at 100.0%.
- Do not weaken CI gates.
- Mark validation complete only after the final source commit's hosted CI result is verified.
