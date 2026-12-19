# Increment 1005 — Parser token-stream preflight contract tests

Date: 2026-12-20
Branch: `main`
Base: `d2b013b9db4e6c14e3cd8db326bb1cb8e122092c`

## Goal

Add direct regression coverage for `validateTokenStreamSourceOrder`, the Parser's preflight gate that validates EOF placement, token kinds and payloads, source spans, and monotonic source coordinates before parsing or resolver callbacks.

## Scope

- Keep all cases in the existing `parser/parser_test.go`; do not create another Parser test file.
- Add a table-driven contract test that checks accepted synthetic/positioned streams and representative rejection paths.
- Assert both diagnostic message and source position where applicable.
- Make no production-code changes unless a reproducible defect is found.
- Inspect CI jobs and artifacts again; do not claim tests passed without runner evidence.

## Checklist

- [x] Inspect current `main`, the preflight implementation, and existing direct/indirect coverage.
- [x] Archive this plan before implementation.
- [ ] Add consolidated direct preflight contract cases to `parser/parser_test.go`.
- [ ] Review test inputs against preflight validation order and expected source positions.
- [ ] Inspect current Go CI and Runner Diagnostic results; record actual outcomes only.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` incrementally.

## Guardrails

- No production behavior change in this increment.
- Do not add a new Parser test file.
- Pending/queued workflows are not passes or code failures.
- Keep test execution, coverage, race, fuzz, and vet status explicitly unverified until supported by runner evidence.
