# Increment 2174 — CR pushback token string fixtures

## Scope
Keep the CR/CRLF stream-position tests focused on pushback behavior rather than name-kind classification.

## Changes
- Use the PostScript string token `(x)` in all three CR pushback scenarios.
- Preserve the existing StringKind assertion branch and expected payload `x`.
- Do not alter lexer/parser name semantics.

## Progress
- [x] Update all three fixtures in vm/vm_test.go.
- [ ] Run focused and full Go tests locally; CI ignored.

Status: committed; local verification pending.
