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
- [x] Add 20 consolidated direct preflight contract cases to the existing `parser/parser_test.go` in commits `4b44e7c6dcc222ea2c9c488ec1ff029fbbc1d96c`, `10776b2a64781eb1ba15537a2e943b675308467e`, and `3e9e9cfc6d514dd3b299fb5c2a539df64f0f929b`, and `4205c2e82c3d8acb6c87681beb57187eef1051ba` (added empty-stream and EOF-only cases).
- [x] Review fixtures against validation order; adjusted the within-token backward-coordinate case to use monotonic byte offsets so it reaches the intended coordinate check.
- [x] Inspect push-triggered Go CI runs `50508952732` and `50509240993` (both pending with no jobs) and Runner Diagnostic runs `50508952766` and `50509241004` (both queued with no logs/artifacts); no runner evidence is available.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with exact commits and unverified CI state.

## Guardrails

- No production behavior change in this increment.
- Do not add a new Parser test file.
- Pending/queued workflows are not passes or code failures.
- Keep test execution, coverage, race, fuzz, and vet status explicitly unverified until supported by runner evidence.
