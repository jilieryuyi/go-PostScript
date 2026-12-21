# Increment 2069 — ReadWrite close flush ordering

## Scope
Cover Close semantics for a ReadWrite File whose reader, writer, and closer are the same host endpoint.

## Work
- [x] Verify Close attempts output Flush before host Close.
- [x] Verify Flush and Close errors are both discoverable through errors.Is.
- [x] Verify Close remains terminal after either/both failures and retry is idempotent.
- [x] Verify Close does not read/drain the input side of a shared ReadWrite endpoint.
- [x] Verify no writes are performed during Close.
- [x] Verify reads and writes are rejected after terminal Close.
- [x] Reuse vm/vm_test.go; no new test file.
- [ ] Run focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
- Regression commit: 4032875b8e193d0c725abb344d645a281c2759af.
- Formatting follow-up: 61fc07b761bca7fa8b351992f7048e65124d30b4.
- Existing object.File.Close implementation already follows the intended lifecycle; no production change was justified.

## Status
Regression authoring and plan documentation complete. Runtime validation and hosted CI are pending; no test pass is claimed.
