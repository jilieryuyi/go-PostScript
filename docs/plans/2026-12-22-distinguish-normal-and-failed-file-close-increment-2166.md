# Increment 2166 — distinguish normal Close from failed terminal Close

## Problem
The File state exposed only IsClosed(). Both a normal Close and a Close that returned a host error are terminal, but VM read/readline need different retry behavior:
- a normally closed readable file preserves the established EOF result (false);
- a file whose terminal Close failed must reject retries as closed/unusable.

Treating every closed file as an error broke the closed-file operator matrix. Treating every closed file as EOF hid a previous host Close failure.

## Change
- Store the terminal Close result on object.File and expose it through CloseError().
- Preserve joined flush/close errors when both fail.
- In readStreamByteWithEOFPolicy, return EOF for normally closed files and a contextual error wrapping CloseError() when terminal Close failed.
- Update the readline EOF-close recovery test to require a closed-file error on retry and unchanged operands.
- Preserve the normal-close behavior matrix and CR lookahead deferred-EOF semantics.

## Acceptance
- [x] Normal Close remains terminal and idempotent.
- [x] Failed Close result remains inspectable after endpoints are released.
- [x] read/readline retries after failed EOF Close return closed-file errors.
- [x] read on a normally closed readable file continues to return false.
- [x] Tests remain consolidated in vm/vm_test.go.
- [ ] Run focused and full Go tests; CI ignored.

## Status
Implementation and regression updates committed directly to main. Runtime validation pending.
