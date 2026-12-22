# Increment 2175 — CR pushback name kind and worktree synchronization

## Findings
- A bare PostScript name `x` is an executable `NameKind`; it is not a literal name or a string.
- The current main fixtures are `a\r(x) `, `(x)\rZ\n`, and `a\r\n(x) `, with proper Go CR/LF escapes.
- Failure output showing the literal text `\\r` / `\\n` and a false readline terminator does not match these current fixtures; synchronize the local worktree with main before rerunning.

## Changes
- Accept and assert executable `NameKind` in the shared CR pushback test helper.
- Preserve LiteralNameKind and StringKind checks.
- No runtime lexer/parser/readline changes.

## Progress
- [x] Update vm/vm_test.go.
- [ ] Run focused and full Go tests after worktree synchronization; CI ignored.

Status: committed; local verification pending.
