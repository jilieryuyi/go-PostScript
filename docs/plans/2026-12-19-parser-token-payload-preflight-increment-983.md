# Increment 983 — Parser token-payload preflight and resolver isolation

- [x] Added regression subcases for an early valid EncodedName followed by a malformed structural delimiter or integer payload; both assert zero resolver calls.
- [x] Extended `validateTokenStreamSourceOrder` to validate structural delimiter payloads and ordinary atom payloads before parsing begins.
- [x] Kept token-kind/span/coordinate checks ahead of payload validation, preserving existing source-order diagnostics; all-zero synthetic tokens continue through the same payload contract.
- [x] Kept both regression subcases inside the existing resolver-preflight test in `parser/parser_test.go`; no new test file.
- [ ] Review whether homogeneous arrays and BOS payloads require a separate depth-aware preflight pass; do not duplicate complex materialization validation without evidence.
- [ ] Inspect queued/cancelled CI and obtain real validation output if available; CI runner outages must not block independent work.
- [x] Incrementally updated this plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG with exact evidence.

## Evidence-backed progress

- Test commit: `be226dce25867c085860dfc349cc0b7a2a38a9ae`.
- Parser change: `5757d12b522277435145a6c751eeae7bcc2f5905`.
- A later malformed `ArrayStart` payload now fails during preflight with `invalid [ token payload: string`; a later malformed Integer payload fails with `invalid integer token payload: string`. In both regressions the earlier EncodedName resolver remains uncalled, cursor/depth remain zero, and no AST is returned.
- The preflight still checks token kind, byte span, and coordinates before the payload checks, so existing source-order/span error precedence is retained.
- Homogeneous-number-array and BOS deep payload validation are deliberately left for a separate depth-aware audit; this increment does not claim complete payload preflight for those token families.

## Baseline

- Branch: `main`.
- Starting code/test HEAD: latest main includes Parser source-span matrix and prior preflight corrections; test file blob `899df33712f5a00c2842a122bb99b82a81fea2b7`.
- `Parser.parse` calls `validateTokenStreamSourceOrder` before consuming tokens, but the validator currently checks kind/span/coordinate ordering and EOF framing only. Structural payloads (except EOF) and atom payloads are validated later in `parseObject`.
- This allows a resolver callback on an earlier EncodedName to run before a malformed later delimiter or atom is rejected. Increment 983 will pin this down and move the simple payload checks into the non-mutating preflight.
- No local Go command execution is available through this workflow. Never mark tests/format/race/fuzz/Vet/coverage as passed without actual output.


## CI observation

- Go CI #3016, Run `50503147832`, job `test`: queued; no steps/logs available.
- Runner Diagnostic #2630, Run `50503147719`, job `Go validation on ubuntu-slim`: queued; no steps/logs available.
- The same two runs are associated with implementation commit `5757d12b522277435145a6c751eeae7bcc2f5905`.
- No actionable CI failure is available to fix yet. Validation remains pending.
