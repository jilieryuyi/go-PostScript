# Increment 204 — Mutual BOS sequence graph snapshot identity

## Goal

Verify that Parser's single snapshot context preserves pointer identity and cycle closure across two distinct BinaryObjectSequence payloads referenced from each other, while detaching both sequences from caller-owned data.

## Scope

- Add one focused test to existing `parser/parser_test.go`.
- Build two distinct BOS sequence pointers whose object payloads reference each other.
- Supply both pointers as separate token values to `New`.
- Assert the two cloned pointers are distinct from their source pointers, the two token values point to the same cloned instances used by the mutual edges, and the cycle closes on the cloned graph.
- Mutate source metadata after `New` and verify the snapshot is unchanged.
- No new test file; no production changes unless a concrete defect is demonstrated.

## Checklist

- [x] Review existing shared-sequence, self-cycle, cross-token shared-slice, and caller-mutation tests.
- [x] Identify mutual references between two distinct sequence pointers as a focused graph-identity case not directly asserted by existing tests.
- [x] Archive this incremental plan before implementation.
- [x] Add regression test in existing Parser test file.
- [x] Update development status and development log.
- [ ] Run gofmt and focused/full tests if Go execution is available; record exact limitations otherwise.
- [x] Inspect push workflow runs and commit status.

## Verification status

- Test and plan changes are committed on `main`.
- No local Go command output is available; gofmt and focused/full tests remain unverified.
- Push workflow and combined status results are recorded in the development status/log.

## Completion criteria

The cloned graph contains exactly one clone per source sequence pointer, both mutual edges point to the corresponding cloned instances, and mutations to the original sequence headers do not affect the snapshot. Test execution is only marked successful with actual Go command output.
