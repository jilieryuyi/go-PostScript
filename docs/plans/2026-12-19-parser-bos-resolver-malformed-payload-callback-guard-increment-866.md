# Increment 866 — Resolver callbacks remain suppressed for malformed BOS name payloads

Date: 2026-12-19  
Branch: `main`  
Status: **Plan archived; implementation in progress**

## Goal
Strengthen the Parser-side resolver boundary regression so malformed Type 3/6 name records are proven not to invoke caller-controlled resolver callbacks for both invalid sentinel metadata and invalid payload representations.

## Plan
- [x] Archive this plan before implementation.
- [ ] Extend the existing `TestBinaryObjectNodeValidatesSystemNameMetadataBeforeResolver` in `parser/parser_test.go`; do not create a new test file.
- [ ] Cover both Type 3 and Type 6 with invalid encoded-name metadata and wrong payload types.
- [ ] Assert the structural diagnostic and zero resolver callbacks for every malformed case.
- [ ] Preserve the existing valid shared-reference resolver coverage and callback semantics.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- [ ] Inspect the latest CI/runner result; CI failure must not block the next increment.
- [ ] Report runtime formatting/tests as pending unless an actual execution result is available.

## Acceptance
- All malformed Type 3/6 cases fail before the resolver is called.
- The regression remains in the existing Parser module test file.
- No new test file is introduced.
- No test pass or coverage percentage is claimed without execution.
