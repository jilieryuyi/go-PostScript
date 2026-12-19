# Increment 755 — atomic token payload type matrix

- [x] Audit `validateAtomPayload` and existing atomic-payload fuzz coverage; `FuzzParserAtomicPayloadLateFailure` already exercises all ten supported kinds with one valid and one invalid payload per generated case.
- [x] Add a deterministic table-driven matrix for all ten supported atomic kinds, including multiple wrong Go payload types per kind.
- [x] Exercise validation through `parseObject`, asserting valid atoms advance exactly one token and invalid payloads return `SyntaxError` without advancing the cursor or changing depth.
- [x] Verify executable flags for Name and EncodedName literal/executable variants.
- [ ] Keep tests in `parser/parser_test.go`; no new test file.
- [ ] Run gofmt, focused tests, parser/full tests, race, and vet when a runnable Go environment is available; no unexecuted checks may be marked passed.
- [ ] Review CI independently; failures do not block development.

## Completion
- Status: regression matrix implemented; runtime verification pending.
- Runtime verification: pending; gofmt, focused tests, parser/full tests, race, and vet have not been executed; no pass claimed.
- Branch: `main`.

- Test commit: `0fae6611bf11979dfcdcf08c790ac4626b927cb8`.

- CI result: Go CI #2581 and Runner Diagnostic #2195 failed. Both jobs returned `steps=null` and `logs_url=null`; no actionable failure detail was exposed. CI failure does not block development.

- CI result: Go CI #2581 and Runner Diagnostic #2195 failed; jobs had `steps=null` and `logs_url=null`, with no actionable diagnostic.
