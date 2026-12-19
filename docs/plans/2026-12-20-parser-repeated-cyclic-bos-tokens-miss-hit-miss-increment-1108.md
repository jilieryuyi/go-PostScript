# Increment 1108 — Repeated BOS token roots over one cyclic payload: miss-hit-miss

## Goal
Exercise three separate BOS token roots that reuse one shared cyclic sequence and the same encoded-name index. Resolver outcomes are miss, hit, then miss. This checks that cycle expansion state and per-occurrence resolution state are reset across token roots without caching a prior hit or miss.

## Findings
- Existing tests cover two top-level roots inside one BOS sequence with same-index miss then hit.
- Existing tests cover repeated BOS tokens resetting cycle expansion state and shared cyclic sequences across token roots, but not a three-token miss-hit-miss outcome sequence on the same encoded-name occurrence.
- Existing same-index per-occurrence tests use two occurrences, not a three-step transition proving a successful middle resolution does not leak to the later token root.

## Incremental checklist
- [x] Refresh main HEAD and Actions state.
- [x] Inspect repeated-token cycle-reset and shared cyclic root Resolver tests.
- [x] Confirm no direct three-token miss-hit-miss test over one reused cyclic sequence.
- [x] Archive plan before implementation.
- [ ] Add regression to existing `parser/parser_test.go`.
- [ ] Assert callback order, per-token finite cycle closure, miss/hit/miss AST semantics, token spans, Parser state, and cached Parse behavior.
- [ ] Recheck CI and inspect runner logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Starting HEAD: `a75f21dc57b42341bc5a0d2dbcd8e551af258e38`.
- Latest observed Go CI run `50531179144` pending with no jobs; Runner Diagnostic `50531179108` queued without steps/logs.
- Test execution remains unverified.
