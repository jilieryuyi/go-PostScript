# Parser nested composite source-order and diagnostic fixture cleanup — Increment 957

## Evidence

CI #2517 (commit `8cabe72`) confirms the missing opener/closer End spans and EOF-boundary cursor expectation from Increment 956 are corrected. Remaining failures identify:
- `FuzzParserSequentialCompositeDepthRecovery`: generated source line/column coordinates reset for each sibling and closing-token offsets are reversed for inner-to-outer append order.
- `FuzzParserNestedCompositeEOFRollback`: operands are appended after each opening token but use offsets beyond subsequent nested opening tokens.
- `FuzzParserNestedCompositeAtomPayloadMatrix`: expected diagnostics use lowercase token names while current Parser diagnostics preserve the lexer's token-kind spelling for several kinds.
- `FuzzParserNestedUnknownTokenKindRollback`: unknown token kind is rejected by whole-stream preflight before parsing, so parser cursor remains 0, not the failing root index.

## Scope

- Make sequential depth fixture offsets/columns globally monotonic and order closing spans by append order.
- Place nested-EOF operands between their corresponding opener and next nested opener.
- Align atom payload diagnostic expectations with actual token-kind diagnostic strings.
- Update unknown-token preflight cursor expectation to 0.
- Edit only existing `parser/parser_test.go`.

## Checklist

- [x] Inspect CI #2517 and verify Increment 956 fixes are no longer reported.
- [x] Archive plan before implementation.
- [x] Made sequential depth positions globally monotonic on one source line and assigned increasing offsets to inner-to-outer closing tokens; placed nested EOF operands between each opener and the next opener.
- [x] Aligned six atom payload diagnostic strings with current token-kind spelling and set unknown-token preflight cursor expectation to 0.
- [x] Updated development plan/status/log; CI is triggered by the code commit.

## Acceptance

The targeted fuzz fixtures pass source-order preflight and reach the intended depth, EOF, payload, and unknown-token branches; Parser production validation remains strict.
