# Increment 1968 — Procedure operands in array operators

## Scope
Complete the next slice of the ProcedureKind payload audit by treating procedures consistently as array operands in the VM's shared array access paths.

## Findings and changes
- The shared runtimeArray helper accepted ArrayKind only, even though ProcedureKind is reported as PostScript arraytype and length already exposes its element count.
- Indexed get/put and interval operations therefore rejected procedures as non-arrays, while also lacking a shared malformed-procedure payload check at those entry points.
- runtimeArray now validates ProcedureKind via requireProcedure and exposes a detached child snapshot for read/validation paths.
- get, put, getinterval, and putinterval now accept ProcedureKind. Existing copy/aload/astore paths also inherit procedure support through runtimeArray.
- getinterval continues returning an ArrayKind view/slice, not a ProcedureKind value.
- Added grouped regression coverage to vm/vm_test.go for malformed payload rejection, operand preservation, and valid procedure indexing/interval access.

## Progress
- [x] Audit shared array runtime helper and array-consuming operators.
- [x] Validate ProcedureKind payloads in runtimeArray.
- [x] Extend get/put/getinterval/putinterval to procedure operands.
- [x] Add grouped malformed-payload and valid-procedure regressions in existing vm/vm_test.go.
- [ ] Review mutation/copy aliasing semantics for procedure operands.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, and hosted CI acceptance.

## Validation notes
Hosted Actions runs are queued at the latest poll. No local Go execution is claimed; queued runs are not considered passing.

- [x] Add successful mutation regressions for put and putinterval on procedures.
- [x] Add successful copy regression for procedure source and destination.
- [ ] Final mutation/aliasing review and all validation gates remain pending.
