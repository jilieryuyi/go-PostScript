# Parser Coverage Increment 66 — CI trigger noise reduction

Date: 2026-12-18

## Goal

Reduce unnecessary hosted-runner allocations while preserving runner diagnostics for changes that can affect Go validation.

## Findings

- The independent Runner Diagnostic workflow was triggered by `docs/**` changes.
- Documentation-only commits do not alter Go sources, module dependencies, or workflow definitions and do not need a Go runner diagnostic.
- The canonical Go CI already excludes documentation-only changes.

## Changes

- Removed `docs/**` from push and pull_request path filters in `.github/workflows/runner-diagnostic.yml`.
- Kept Go source, go.mod, go.sum, and workflow changes as diagnostic triggers.
- Kept `workflow_dispatch` available for explicit manual diagnostics.
- No Go source or test changes.

## Completion

- [x] Audit workflow path filters.
- [x] Remove documentation-only runner diagnostic triggers.
- [x] Preserve manual diagnostic dispatch and code-related triggers.
- [ ] Confirm a future code-changing commit receives a runner and observable workflow steps.
- [ ] Obtain successful go test and Lexer/Parser coverprofiles.

This is CI trigger-noise reduction only. It does not resolve hosted runner allocation failures or establish test/coverage results.
