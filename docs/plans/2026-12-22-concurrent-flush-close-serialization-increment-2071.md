# Increment 2071 — Concurrent Flush/Close serialization

## Scope
Validate that the File mutex serializes an in-flight output Flush against Close, including a failed Flush, and that terminal cleanup remains exactly-once.

## Work
- [x] Block a writer Flush and start Close concurrently.
- [x] Verify Close cannot complete while Flush owns the File operation lock.
- [x] Make the blocked Flush return a sentinel error and verify the error reaches its caller.
- [x] Verify Close proceeds after Flush returns, performs its own output flush, and closes the resource once.
- [x] Verify repeated Close does not repeat Flush or underlying Close.
- [x] Reuse vm/vm_test.go; no production code or new test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Initial test commit: 1cad8f47c43dc95be17144a66d9e2191259c5275.
- Error-path assertion: 7be6333330af41d2d79922a12bfe658d4cef573d.
- Helper correction: 5e0197a3439925fcd7519bfea8c3d9a5cc78f2a3.
- Audited object.File uses one mutex across Flush, Write, Read, and Close. Close waits for in-flight operations, attempts output flush and host Close, then releases endpoints even when errors occur. Existing implementation matches the tested contract; no production change justified.

## Status
Regression authoring complete. Runtime validation and hosted CI pending; no test pass is claimed.
