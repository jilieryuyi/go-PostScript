# Increment 1783 — Reject invalid buffered discard counts

## Goal
Strengthen readable-file Flush boundary coverage for non-conforming buffered readers whose Discard method reports a count smaller than, negative to, or larger than the requested buffered byte count.

## Scope
- Extend the existing read-only and ReadWrite input-discard failure table tests in object/object_test.go.
- Cover negative and oversized Discard counts in addition to zero/partial counts and explicit errors.
- Verify Flush reports io.ErrUnexpectedEOF and preserves wrapper pushback on every invalid count.
- Reuse failingDiscardReader and existing tests; no new file/helper.
- Continue tracking the queued CI backlog and repair any failures once jobs execute.

## Progress
- [x] Inspect existing Discard failure coverage and File.Flush count validation.
- [x] Add negative and oversized count cases to both existing test tables.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage.
- [ ] Monitor hosted CI and remediate failures.

Status: regression coverage committed; validation pending.
Source commit: b5550fc9dc45c18090ed19e34110fcf34635e516.
