# Increment 216 — Parser cyclic BOS sequence snapshot identity

## Goal

Verify that Parser snapshots preserve pointer identity across multi-node cyclic BinaryObjectSequence graphs while detaching every sequence and object-record backing array from caller-owned data.

## Scope

- Add one focused regression test to the existing `parser/parser_test.go`.
- Construct a three-sequence reference cycle A -> B -> C -> A.
- Include repeated references to the same sequence in the root payload.
- Verify the cloned graph closes onto the cloned A (not the caller-owned A), repeated references resolve to the same cloned pointer, and every cloned sequence is distinct from its source.
- Mutate cloned object records and verify the caller-owned records remain unchanged.
- Change production code only if a reproducible defect is found.

## Checklist

- [x] Review the sequence clone's seen-map registration order and object-region population guard.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestNewPreservesCyclicBOSSequenceIdentity` to existing `parser/parser_test.go`, covering A -> B -> C -> A, repeated A references, detached pointers, and source-record isolation.
- [x] Update development plan, status, and log.
- [x] Record validation honestly: no runnable Go checkout/command output was available; gofmt and focused/full tests remain unverified.
- [x] Inspect CI: Go CI Run 50322760104 / Job 155229626001 and Runner Diagnostic Run 50322759717 / Job 155229622422 both failed; Jobs API returned null logs URLs and null step details.

## Completion criteria

A multi-node cyclic BOS pointer graph is cloned without recursion overflow, preserves repeated-reference identity, closes cycles entirely within the snapshot, and does not share mutable object records with the source graph.
