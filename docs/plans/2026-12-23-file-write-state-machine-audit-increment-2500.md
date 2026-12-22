# Increment 2500 — File.write state machine and retry semantics audit

## Goal
Audit ordinary Write and WriteDiscardingUnread across writer result combinations, committed prefixes, shared endpoint state, and retry ordering.

## Checklist
- [x] Audit zero-length writes and access/closed guards.
- [x] Audit negative and oversized writer counts, including accompanying errors.
- [x] Audit zero-progress writes with nil/error and short-write normalization.
- [x] Audit positive partial/full writes with nil, non-EOF error, and EOF-like error results.
- [x] Audit independent versus shared endpoint UnreadByte invalidation and pushback preservation.
- [x] Audit WriteDiscardingUnread eligibility revocation and delayed pushback discard until positive commit.
- [x] Audit shared EOF reopening only after positive committed bytes.
- [x] Audit repeated short-write suffix retries, committed-prefix non-duplication, and deferred read-error ordering.
- [x] Cross-check grouped regressions in object/object_test.go; no demonstrated gap or production defect.
- [ ] Local Go test execution pending; connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
The write path validates writer counts before applying committed-progress transitions. Invalid counts return a diagnostic (joined with any writer error) and are not treated as committed bytes. Valid zero-progress writes invalidate ordinary unread eligibility but do not reopen shared EOF or consume queued pushback; short writes without a writer error normalize to io.ErrShortWrite. Positive partial/full writes preserve the writer's original error when supplied.

For shared endpoints, ordinary writes preserve wrapper pushback and deferred read errors, and enable coalescing only after positive progress. WriteDiscardingUnread revokes UnreadByte eligibility when a non-empty attempt begins, but only discards queued pushback after a positive committed count. Repeated suffix retries preserve already committed prefixes and stream order.

Existing tests cover the result matrix, invalid-count recovery, EOF ownership, pushback/deferred-error ordering, discard-unread behavior, and repeated partial retries. No justified source or test changes were identified.

## Status
Static implementation/test audit complete. Runtime verification pending.
