# Increment 1630 — File operator contract audit

## Scope
Audit PostScript file operators against File stream semantics, operand-stack atomicity, access validation, and host I/O error propagation.

## Completed
- Reviewed read/readstring/readhexstring/readline and write/writestring/writehexstring coverage.
- Added deferred non-EOF reader error regression for read: data and true are returned first, then the original error; operands remain unchanged on error and the file remains open.
- Reviewed bytesavailable known/unknown/EOF and pushback coverage.
- Reviewed token scanner delimiter handling and stack-error coverage.
- Added closefile regression: host Close error propagates through errors.Is, the file operand remains on the stack, and the underlying Close is called once.
- Kept all related tests in vm/vm_test.go.

## Remaining
- [ ] Finish boundary and lifecycle audit for the remaining operator family.
- [ ] Hosted CI acceptance and fixes.
