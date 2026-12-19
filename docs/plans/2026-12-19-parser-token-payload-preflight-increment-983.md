# Increment 983 — Parser token-payload preflight and resolver isolation

- [ ] Reproduce resolver side effects when a valid early EncodedName precedes a malformed later structural or atom token.
- [ ] Extend the existing complete-token preflight to validate structural delimiter payloads and ordinary atom payloads before parsing begins.
- [ ] Preserve existing source-order/span diagnostic precedence and zero-position synthetic-token compatibility.
- [ ] Keep regression cases in `parser/parser_test.go`; avoid new test files and group related cases in the existing resolver-preflight test.
- [ ] Review whether homogeneous arrays and BOS payloads require a separate depth-aware preflight pass; do not duplicate complex materialization validation without evidence.
- [ ] Inspect queued/cancelled CI and obtain real validation output if available; CI runner outages must not block independent work.
- [ ] Incrementally update this plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG with exact evidence.

## Baseline

- Branch: `main`.
- Starting code/test HEAD: latest main includes Parser source-span matrix and prior preflight corrections; test file blob `899df33712f5a00c2842a122bb99b82a81fea2b7`.
- `Parser.parse` calls `validateTokenStreamSourceOrder` before consuming tokens, but the validator currently checks kind/span/coordinate ordering and EOF framing only. Structural payloads (except EOF) and atom payloads are validated later in `parseObject`.
- This allows a resolver callback on an earlier EncodedName to run before a malformed later delimiter or atom is rejected. Increment 983 will pin this down and move the simple payload checks into the non-mutating preflight.
- No local Go command execution is available through this workflow. Never mark tests/format/race/fuzz/Vet/coverage as passed without actual output.
