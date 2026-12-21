# Increment 1630 — File operator contract audit

## Scope
Audit PostScript file operators against File stream semantics, operand-stack atomicity, access validation, and host I/O error propagation.

## Completed in this increment
- Reviewed existing coverage for read, readstring, readhexstring, readline, write, writestring, writehexstring, flushfile, and closefile.
- Added read operator regression for data plus deferred non-EOF reader error.
- Verified byte/true result on first read; original error on the next read; unchanged operands on error; file remains open for non-EOF errors.
- Kept tests grouped in vm/vm_test.go.

## Remaining
- [ ] Finish auditing bytesavailable, token, closefile, and boundary/stack behavior for the full operator family.
- [ ] Hosted CI acceptance and fixes.
