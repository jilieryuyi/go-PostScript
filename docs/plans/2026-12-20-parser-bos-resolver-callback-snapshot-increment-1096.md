# Increment 1096 — Resolver callback cannot mutate the Parser BOS snapshot

## Goal
Prove that a Resolver callback which mutates caller-owned BOS object storage through a closure cannot alter the Parser's detached token snapshot during final AST materialization.

## Findings
- New snapshots token payloads and the complete BOS object graph during construction.
- Existing TestNewBOSInputSnapshotIsolatedFromCallerMutation mutates caller-owned objects between New and Parse.
- Existing Resolver tests cover reentrancy across independent Parser instances and concurrent use of a shared Resolver.
- Missing timing boundary: mutate the original BOS object table from a Resolver callback after grammar preflight has completed but before later records are materialized.
- Same-Parser recursive Parse is explicitly unsupported by the sync.Once single-flight contract; avoid a hanging test.

## Incremental checklist
- [x] Inspect Parser Parse/sync.Once semantics, BOS snapshot cloning, and existing Resolver concurrency/reentrancy tests.
- [x] Confirm same-Parser recursive Parse is documented as unsupported; no deadlock-prone test.
- [x] Identify callback-time mutation of caller-owned BOS storage as a distinct snapshot-isolation boundary.
- [x] Archive this plan before test changes.
- [x] Add one grouped test in parser/parser_test.go: first BOS object resolves; callback mutates the caller's later object; Parser still materializes the original snapshotted value.
- [x] Assert callback mutation actually occurred, AST preserves the original second record, and repeated Parse returns the same cached Program without another callback.
- [ ] Keep tests grouped; no production change unless the regression exposes a defect.
- [ ] Inspect CI and run tests only when actual runner logs become available.

## Validation state
- Previous test commit: 38e0c5bcfa2b7e23e724d0866a2b5b9c6a578c8e.
- Test commit: `fd7a28ee218f424831ef963a13261ac7346f80e9`.
- Go CI #3201 (run 50528689645) had no jobs at last inspection.
- Runner Diagnostic #2815 (run 50528689626) remained queued without logs.
- CI discovery immediately after the test push returned no workflow runs.
- No test execution evidence available.