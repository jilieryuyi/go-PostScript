# Increment 2502 — File.UnreadByte and pushback lifecycle audit

## Goal
Audit wrapper-level pushback eligibility, replay rules, deferred terminal/error ordering, shared endpoint append behavior, and concurrent serialization.

## Checklist
- [x] Audit nil/closed/access guards and the single queued pushback invariant.
- [x] Audit repeated UnreadByte rejection and eligibility after consuming the pushed-back byte.
- [x] Audit multi-byte Read eligibility (last returned byte), zero-length Read, empty Read, invalid Reader counts, and data+error results.
- [x] Audit pushback-before-deferred-error/EOF ordering with larger Read buffers.
- [x] Audit independent versus shared endpoint EOF behavior and shared append/write interactions.
- [x] Audit Write, WriteDiscardingUnread, Flush, and Close effects on pushback and unread eligibility.
- [x] Cross-check concurrent Read/Write/Flush/Close/UnreadByte serialization tests.
- [x] Existing object tests cover the reviewed state transitions; no demonstrated production defect or justified missing regression.
- [ ] Local Go runtime verification pending; connected GitHub repository interface does not provide a local Go shell. CI is ignored.

## Findings
UnreadByte requires a readable, open file, no already-queued pushback byte, and a valid last-read byte. It queues exactly one byte without losing the last-byte eligibility; consuming that byte establishes a new Read result and permits a subsequent UnreadByte. Repeated UnreadByte without an intervening successful Read is rejected.

Read maintains eligibility for the last byte returned, including the last byte of a multi-byte read. Zero-length reads do not alter eligibility; empty reads, invalid counts, and applicable error/EOF transitions invalidate stale history. Data returned with an error is delivered before the deferred error, and queued pushback remains ahead of that deferred result.

Shared ReadWrite endpoints retain pushback ordering when writes append new input. Ordinary writes and WriteDiscardingUnread differ in when queued pushback is discarded; positive shared writes reopen EOF ownership while preserving queued pushback as designed. Flush invalidates stale host-read history when input advances, and successful input Flush discards pushback. Close clears all wrapper state.

Existing tests cover pushback round trips, repeated UnreadByte rejection, multi-byte/data+error behavior, deferred EOF/error ordering, shared append, partial write/Flush recovery, and concurrent serialization. No demonstrated production defect or sufficiently grounded test gap was found, so no source or test changes were made.

## Status
Static implementation/test audit complete. Runtime verification pending.
