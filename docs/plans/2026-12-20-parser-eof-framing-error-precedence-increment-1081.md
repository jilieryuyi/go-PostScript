# Increment 1081 — EOF framing error precedence

Date: 2026-12-20
Branch: `main`

## Goal
Specify the parser's deterministic error precedence when an EOF token is followed by malformed externally supplied tokens. EOF framing must be rejected before later token-kind or payload validation, and before resolver callbacks.

## Findings
- `validateTokenStreamSourceOrder` locates the first EOF and rejects any trailing tokens before validating individual token kinds, payloads, or source spans.
- Existing EOF framing tests cover duplicate EOF and a valid integer after EOF.
- Existing unknown-kind and malformed-payload tests cover those errors independently, but do not lock their precedence against an earlier EOF framing violation.

## Tasks
- [x] Inspect EOF framing scan and existing malformed EOF / unknown-kind / payload tests.
- [x] Archive this plan before test edits.
- [ ] Add table-driven precedence cases for unknown token kind and malformed atom payload after EOF.
- [ ] Assert the first EOF location and exact framing error, zero resolver calls, unchanged parser state, and cached error.
- [ ] Keep tests in existing `parser/parser_test.go`; no new test file.
- [ ] Update plan/status/log and inspect Actions.
- [ ] Do not claim tests pass without execution logs.

## Acceptance criteria
An earlier EOF framing violation wins over validation errors in trailing tokens; malformed streams cause no resolver side effects or parser-state mutation.
