# Increment 1042 — Ignore candidate names on Resolver misses

Date: 2026-12-20
Implementation commit: `8ba2415b639df6489062778a3f831dec3f1ab573` (non-empty Resolver-miss regression)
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
- [x] Add `TestParserResolverMissIgnoresNonEmptyCandidate` to existing `parser/parser_test.go`, covering ordinary EncodedName plus BOS Type 3 executable/literal and Type 6 names.
- [x] Assert Resolver call order/count, original encoded indices and literal flags, ordinary source text, token kinds, executable attributes, and absence of rejected candidate-name leakage.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `8ba2415b639df6489062778a3f831dec3f1ab573`: Go CI #3125 (`50517772908`) is pending with zero jobs allocated; Runner Diagnostic #2739 (`50517772840`) has one validation job queued without steps/logs.
