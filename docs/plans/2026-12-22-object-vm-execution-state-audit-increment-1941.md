# Increment 1941 — Object/VM execution and runtime-state consistency audit

## Scope
Audit the runtime boundary from converted PostScript objects through VM scheduling and operator execution, emphasizing identity, access control, stack atomicity, and interpreter state restoration.

## Findings
- Ordinary scheduling dispatches procedures and executable arrays in source order; literal procedures remain operands. Explicit exec invokes arrays regardless of their executable attribute while still enforcing execute access.
- Managed runtime arrays use shared object.Array references. Scheduling and execution expansion use detached snapshots so later mutations do not rewrite already-pending work. Literal inline arrays are normalized into managed references when entering runtime operations.
- Access restrictions apply to shared Array/String/Dictionary payloads, so aliases observe monotonic permission changes. ExecuteOnly arrays can execute without allowing content reads.
- bind traverses executable procedures and reference-backed arrays, tracks the active recursion path rather than globally rejecting shared acyclic aliases, rejects cycles, and delays reference-array writes until the full traversal validates.
- Execution-stack batch scheduling and procedure-scope reservation preflight complete capacity before mutation. Repeat/loop/for/forall markers retain control metadata; forall snapshots source values before callback execution.
- Execute acquires a stable admission guard before reading mutable context fields, rejects reentry and shallow-copy identity bypasses, validates callback changes to protected interpreter/context state, and restores caller stack identities on exit.
- On failure or panic, pending execution references are cleared, dictionary-stack membership is restored to the entry snapshot, and random state is rolled back. Completed mutations to shared composite contents/access permissions are intentionally not treated as dictionary-scope membership and remain observable according to the existing tests.
- Existing vm/vm_test.go contains extensive consolidated regression suites for these behaviors, including nested interpreters, panic/error paths, stack capacity, access aliases, BOS identity, bind cycles, and reuse after failure.

## Existing tests and decision
No evidence-backed runtime defect or material missing regression case was identified. No production or test changes were justified; no new test files were created.

## CI
- Canonical Go CI is path-filtered to Go source, module files, workflow files, and parser corpus fixtures.
- Latest visible runs #5338–#5347 remain queued on earlier source SHAs and do not validate this audit revision.
- This increment changes documentation only and does not trigger the Go CI push workflow.
- No local Go test execution is claimed.

## Acceptance
- [x] Object-to-VM dispatch and execution semantics reviewed.
- [x] Composite identity, aliasing, access restrictions, and detached snapshots reviewed.
- [x] bind graph traversal and atomicity reviewed.
- [x] Execution stack/control scopes and cleanup reviewed.
- [x] Interpreter guard, state integrity, rollback, and reuse reviewed.
- [x] Existing consolidated VM tests and CI policy reviewed.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and hosted CI acceptance.

## Status
Audit complete; validation pending.
