# Increment 1374 — BOS dual-cycle retry assertion correction

Date: 2026-12-20
Branch: `main`
Failed validation: CI #3528 / run `50591252299`
Validated source SHA: `3f835d465b4d2554d025c510df02049d4f6c154b`

## CI evidence

- Run #3528 completed with conclusion `failure`.
- `gofmt`: passed.
- `go test ./...`: failed only in `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`, seeds 0–3.
- `go test -race ./...`: same four deterministic seed failures.
- Lexer statement coverage: 100.0%; Parser statement coverage: 100.0%; coverage gate passed.
- Lexer fuzz, Parser source fuzz, Parser arbitrary-token fuzz, and `go vet`: passed.
- Diagnostic artifact: `go-ci-diagnostics` (artifact ID `17352062768`).

## Root cause

The failing helper `assertFromW` treated `X.Z` as if it directly closed the active W cycle. The fixture graph has a distinct Z array node between X and W:

`W → X → Z → W`

Starting traversal at W should therefore materialize Z and then emit an empty W cycle-closure node. The implementation output correctly contains that Z node and the empty closure; the test assertion skipped one graph edge. This is a deterministic test expectation defect, not evidence of a parser traversal defect.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1374.1 | Inspect completed CI logs and coverage/fuzz artifacts | [x] Complete |
| 1374.2 | Trace the failing helper and fixture graph from W root | [x] Complete |
| 1374.3 | Archive failure evidence and root cause before editing | [x] Complete |
| 1374.4 | Correct only `assertFromW` in existing `parser/parser_test.go` | [ ] In progress |
| 1374.5 | Verify formatting and focused fuzz seed cases | [ ] Pending |
| 1374.6 | Push fix to main and monitor new CI | [ ] Pending |
| 1374.7 | Confirm full tests, Race, coverage, fuzz, and vet | [ ] Pending |

## Guardrails

- Keep the test in `parser/parser_test.go`; do not add test files.
- Do not weaken coverage or CI gates.
- Source changes must remain on `main`.
