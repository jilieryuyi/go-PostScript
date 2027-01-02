# Increment 510 — Dictionary CopyFrom alias and capacity invariants

## Goal
Exercise CopyFrom when source and destination share composite references, when the source is the destination, and when capacity boundaries reject or accept a merge. Confirm failures are atomic and zero-capacity dictionaries remain well-defined.

## Checklist
- [x] Inspect CopyFrom snapshot, normalization, candidate-building, and capacity-check order.
- [x] Cover source/destination sharing the same composite payload.
- [x] Cover CopyFrom called with the same dictionary and verify no state changes.
- [x] Cover replacement at full capacity and insertion beyond capacity.
- [x] Cover capacity failure leaves destination entries and order unchanged.
- [x] Cover empty and zero-capacity dictionaries.
- [x] Cover Delete and retained external snapshots/aliases.
- [x] Reuse object/dictionary_test.go; no new test file.
- [ ] Run gofmt and focused/full Go tests.

## Expected semantics
CopyFrom merges source entries into the destination, preserving destination-only entries and insertion order. Composite payloads remain shallow references. A failed merge must not mutate destination state. CopyFrom(d) is a no-op. A zero-capacity dictionary accepts no insertions but can copy an empty source.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block development; record observed metadata without inferring causes from missing logs.

## Current verification
- Source inspection shows CopyFrom builds normalized snapshots and a candidate slice before assigning d.entries, so capacity errors should be atomic.
- No production change is planned unless tests reveal a concrete defect.

## Progress
- Added TestDictionaryCopyFromAliasAndCapacitySemantics.
- Covered shared Array payload identity, self-copy with a self-reference, replacement at full capacity, capacity-failure atomicity, zero-capacity behavior, and retained aliases after Delete.
- No production change was required based on the inspected behavior.

- CI for test commit 5b195d33bfc5b0524d44f44fc6f8e0344b7a5bce: Go CI Run 50413515254 and Runner Diagnostic Run 50413515201 both failed. Job records expose steps=null and logs_url=null; root cause is unknown.
