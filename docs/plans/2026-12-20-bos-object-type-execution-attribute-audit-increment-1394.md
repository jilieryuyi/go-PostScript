# Increment 1394 — BOS object type dispatch and execution attributes

Date: 2026-12-20
Branch: `main`
Scope: audit supported BOS object type dispatch (0–10), executable-bit preservation, name/system-name semantics, and malformed type fields. Keep all related regression tests in `lexer/lexer_test.go`.

## Audit observations
- Decoder dispatches supported low-seven-bit object codes 0, 1, 2, 3, 4, 5, 6, 9, and 10; codes 7, 8, and 11–127 are rejected.
- Executable state is extracted uniformly from bit 7 before type-specific decoding.
- Existing tests cover Name and Immediately Evaluated Name execution attributes, all supported type values in mixed records, reserved fields, and every undefined object type.
- A focused gap remains: systematically assert executable-bit preservation for every supported object type across BOS stream encodings 128–131. Existing dedicated execution-attribute coverage is concentrated on name types.

## Incremental checklist
- [x] 1394.1 Audit supported object type dispatch and undefined-code rejection.
- [x] 1394.2 Cross-reference mixed-object, name-attribute, system-name, and malformed-field tests.
- [x] 1394.3 Add table-driven executable-bit preservation coverage for all nine supported object types (0, 1, 2, 3, 4, 5, 6, 9, 10), both executable states, and encodings 128–131 in existing `lexer/lexer_test.go`.
- [x] 1394.4 Review Name / Immediately Evaluated Name `0xffff` system-name sentinel, unsigned 32-bit indices, resolver success/failure, and the rule that Immediately Evaluated Name ignores the literal/executable attribute for unresolved system-name representation; existing tests cover both types and all four encodings.
- [ ] 1394.5 Run targeted/full tests, race, fuzz, vet, gofmt, and verify 100% Lexer/Parser statement coverage.
- [x] 1394.6 Reconcile CI: run 50601335093 was cancelled by the subsequent source push; replacement run 50601485994 is queued and job 156137217178 has no steps (not a pass).
- [ ] 1394.7 Update plan, status, and log with evidence-backed results.

## Validation constraints
- CI run 50601335093 was cancelled by the next source push. Replacement run 50601485994 is queued; its test job 156137217178 has no steps yet.
- Do not claim runtime tests or coverage passed without an actual completed run.
- Keep related tests consolidated in `lexer/lexer_test.go`; do not create another test file.
