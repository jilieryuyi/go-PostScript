# Increment 1042 — Ignore candidate names on Resolver misses

Date: 2026-12-20
Branch: `main`

## Goal
Guarantee that `ResolveSystemName(index)` results are consumed only when `found == true`. A Resolver may return a non-empty candidate name together with `found == false`; Parser must preserve the original encoded reference and must not leak the candidate into AST text/value.

## Scope
- Add a single grouped regression test in existing `parser/parser_test.go`.
- Cover ordinary `EncodedName`, BOS Type 3 executable/literal names, and BOS Type 6 immediately-evaluated names.
- Return a distinct non-empty candidate with `found=false` for each callback.
- Assert callback order/count, original encoded indices/literal flags, token kinds, original ordinary token text, and AST executable attributes.
- No production change unless the test exposes a defect.
- Record CI status and keep test execution claims evidence-based.

## Checklist
- [x] Inspect existing miss, repeated-index, shared-branch, nested-structure, and rollback coverage; avoid duplicating those tests.
- [x] Archive this plan before implementation.
- [ ] Add grouped non-empty-candidate/miss regression to existing `parser/parser_test.go`.
- [ ] Verify ordinary and BOS AST values retain encoded references and candidate names do not leak.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record actual status.
