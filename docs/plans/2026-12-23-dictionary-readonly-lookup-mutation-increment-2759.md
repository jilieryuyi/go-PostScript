# Increment 2759 — read-only dictionary lookup and mutation operator compatibility

## Context

PostScript dictionary operators must respect the distinction between readable and writable dictionaries. A ReadOnly dictionary must remain usable with get and known, while put and undef must reject mutation without changing the dictionary. The VM operator layer should preserve operands when an access check fails before the operation is committed.

## Scope

- Add VM-level regression coverage to the existing vm/vm_test.go.
- Verify get and known successfully read an existing entry from a ReadOnly dictionary.
- Verify put and undef reject a ReadOnly dictionary with a not-writable error.
- Verify failed mutations preserve dictionary contents, access mode, and the complete operand sequence.
- Audit existing operator implementations; change production code only if regression coverage identifies a defect.
- Keep related tests in vm/vm_test.go; do not add a new test file.

## Status

- [x] Increment 2758 full-suite validation confirmed by user feedback; no test rerun.
- [x] Audited operatorGet, operatorKnown, operatorPut, and operatorUndef; each delegates dictionary access enforcement to Dictionary.Get, Dictionary.Put, or Dictionary.Delete before consuming operands.
- [x] Added TestReadOnlyDictionaryGetKnownAllowAndPutUndefReject covering readable lookups, rejected mutations, dictionary immutability, preserved access mode, and operand-stack atomicity.
- [x] Reused vm/vm_test.go; no production code changes and no additional test file.
- Test commit: ec957c3c936a9db0c129ae2a764e0d4fac0f0814.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun a test the user has already executed.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Develop directly on main. Keep VM tests in vm/vm_test.go. Update DEVELOPMENT_PLAN.md. Ignore CI results.
