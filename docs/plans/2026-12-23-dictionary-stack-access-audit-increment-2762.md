# Increment 2762 — dictionary stack and access-permission boundary audit

## Context

Increment 2761 closed the direct dictionary length/maxlength metadata-read gap. Continue auditing the remaining VM paths that expose or schedule dictionaries, with emphasis on the distinction between obtaining a dictionary reference and reading its contents.

## Scope

- Audit currentdict, systemdict, userdict, begin/end, dictstack/countdictstack, and forall for ExecuteOnly and NoAccess dictionaries against PostScript semantics.
- Inspect whether dictstack reference exposure or array writes can indirectly bypass dictionary readability, and verify failure atomicity.
- Do not duplicate behavior already adequately covered by existing tests. Add production changes and regression coverage only for a confirmed semantic gap.
- Keep all VM tests in vm/vm_test.go; do not create another test file.
- Develop directly on main; ignore CI results.
- Wait for user feedback for the full go test ./... -count=1 -v -timeout 300s run and do not rerun it if already executed by the user.

## Status

- [x] Increment 2761 full-suite validation confirmed by user feedback.
- [x] Audited current dictionary metadata paths at a high level: length, maxlength, and dictionary forall explicitly reject unreadable dictionaries; dictionary copy delegates to Dictionary.CopyFrom, which checks source readability and destination writability atomically.
- [ ] Complete the focused introspection/scope audit and add only evidence-backed missing coverage or fixes.
- Completion: planned; audit pending (0%).
