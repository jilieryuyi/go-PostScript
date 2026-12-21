# Increment 1902 — ExecutionContext dictionary lifecycle retry

## Goal
Verify that a failed permanent-dictionary initialization leaves an ExecutionContext reusable, does not retain a partial dictionary base, and that repeated initialization cannot replace an established base.

## Scope
- Reuse the existing `vm/vm_test.go`.
- Attempt initialization with insufficient dictionary-stack capacity.
- Verify failure leaves all permanent dictionary pointers nil and the dictionary stack empty.
- Repair capacity and retry initialization on the same context.
- Verify the permanent system/user dictionary identities and ordering remain stable after a rejected second initialization.
- Construct an interpreter and execute successfully using the recovered context; verify temporary execution resources are released.

## Implementation
- [x] Added `TestExecutionContextDictionaryInitializationFailureCanRetryWithoutLeaks`.
- [x] Reused existing VM test file; no production code change or additional test file.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and failure remediation.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Source commit: `55e96745c585710df1650399c40794503d851199`.
