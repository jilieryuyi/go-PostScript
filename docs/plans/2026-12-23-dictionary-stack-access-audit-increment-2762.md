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
- [x] Audited currentdict/systemdict/userdict: these operators return dictionary references without reading entries; subsequent get operations still enforce the referenced dictionary's access mode, while length/maxlength expose public metadata.
- [x] Audited begin and forall: both reject ExecuteOnly/NoAccess dictionaries before changing operand or execution state.
- [x] Audited end and countdictstack: they manipulate/report dictionary-stack structure without reading dictionary contents; dictstack copies references into a writable array and preserves each dictionary's own access mode.
- [x] Audited dictionary copy: CopyFrom checks source readability and destination writability before mutation; existing VM tests cover permission precedence and atomicity.
- [x] Added TestDictionaryIntrospectionPreservesUnreadableAccess in existing vm/vm_test.go. It covers currentdict/systemdict/userdict/dictstack for ExecuteOnly and NoAccess and verifies that returned references expose only public metadata; get remains blocked for unreadable dictionaries.
- [x] Fixed the subsequent test-build error in TestDictionaryOperatorsRejectUnreadableStringKeysAtomically by capturing `beforeOperands` immediately before invoking the operator; commit `3c09fa9d806e9dab58859882e5deb3667cb9c54e`.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed after the follow-up fixes; no rerun. Ignore CI.
- Completion: 100% (audit, regression coverage, build repair, and user-reported full-suite validation).
