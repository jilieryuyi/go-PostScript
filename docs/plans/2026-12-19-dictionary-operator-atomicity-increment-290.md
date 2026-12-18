# Increment 290 — dictionary operator access and failure atomicity

## Goal
Verify and harden dictionary access behavior across VM get/put/undef/copy operators, with explicit stack and dictionary state preservation on errors.

## Audit findings
- Dictionary Get rejects ExecuteOnly/NoAccess; Put/Delete require ReadWrite.
- VM get/put/undef delegate to the dictionary API before consuming operands, so ordinary dictionary errors should preserve the operand stack.
- Dictionary copy delegates to CopyFrom, which preflights access and capacity before mutating.
- Existing tests cover selected access failures but do not comprehensively exercise VM put/get/undef/copy error paths and successful deletion/reuse.

## Scope
- Add table-driven VM tests for get/put/undef access-denied and malformed-key/capacity failures, checking operands and dictionary snapshots.
- Add successful undef + put capacity-reuse test.
- Add dictionary copy source/destination access mode matrix, verifying no partial mutation and operands preserved on failure.
- Add CopyFrom self-copy and insertion-order/replacement semantics tests at object layer.
- Keep tests in object/object_test.go and vm/vm_test.go.
- Archive plan, status, and log.

## Checklist
- [x] Audit dictionary access and operator mutation ordering.
- [x] Add VM get/put/undef failure-atomicity tests.
- [x] Add delete/reinsert capacity reuse operator test.
- [x] Add CopyFrom access matrix and order/self-copy tests.
- [x] Archive status and development log.
- [x] Inspect CI; runner jobs returned no steps or logs.

## Validation policy
Do not claim gofmt or tests pass without execution evidence. CI failures without logs do not block implementation.


## Implementation record
- Added VM failure-atomicity coverage for dictionary get/put/undef: permission errors, capacity exhaustion, and unsupported key kinds preserve both operands and dictionary entries.
- Added an operator-level undef-then-put test proving deleted capacity can be reused.
- Added dictionary copy permission matrix coverage for unreadable sources and non-writable destinations, asserting destination and operand stack remain unchanged.
- Added object-level CopyFrom tests for source/destination permission modes, replacement-in-place ordering, append ordering, and self-copy stability.
- Tests remain grouped in `object/object_test.go` and `vm/vm_test.go`.
- Test commits: `d95ab7a49d5bbda7b1f551de47eb8b96c10a9af7`, `af8b452caca88f4b35e8ca8a626644f6f73dbc20`, `7ba1f3c103374a30a4e67e678a94ba54f6f63ee1`, `f18e462f0b4a935a98a0536ab5e4b0715e23fceb`.
- gofmt and local Go tests have not been run in this environment.


## CI inspection record
- Go CI run `50351109883`, job `155328307758` (`test`): failed; `steps` and `logs_url` are null.
- Runner Diagnostic run `50351109683`, job `155328305099`: failed; `steps` and `logs_url` are null.
- No evidence that gofmt or Go tests were actually executed.

- Follow-up source hygiene: corrected import-block newline formatting in the two touched test files; commits `1154f0a8f6f3ead8a64efae238e256126061e8dc` and `db95f57cc965b19aa286447a748976f2a829da4e`.

- Final CI check after import correction: Go CI run `50351315901`, job `155329034831`, and Runner Diagnostic run `50351315822`, job `155329034677`, both failed with null steps/log URLs; no test or formatting execution evidence.
