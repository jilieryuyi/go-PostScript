# Increment 282 — dictionary stack inspection operator

## Goal
Implement the PostScript `dictstack` operator so programs can inspect the current dictionary stack without changing it.

## Specification basis
Adobe PostScript Language Reference, Third Edition, operator details for `dictstack`: the operator takes an array, copies dictionary-stack entries into its initial prefix in bottom-to-top order, and returns a subarray describing the populated prefix. The dictionary stack itself is unchanged. See the Adobe PLRM: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## Audit findings
- `DictionaryStack` already stores dictionaries bottom-to-top and exposes its current depth.
- `countdictstack` is registered, but `dictstack` is not.
- `execstack` already establishes the project's array validation, prefix-write, and shared-subarray conventions.
- Tests are consolidated in `vm/vm_test.go`; no separate test file is needed.

## Scope
- Register and implement `dictstack`.
- Require a writable array object with enough capacity for the complete dictionary stack.
- Copy dictionaries bottom-to-top as `DictionaryKind` objects and return a shared prefix view.
- Preserve both operand stack and destination array when validation fails.
- Verify the dictionary stack is unchanged after inspection.
- Keep all regression tests in `vm/vm_test.go`.

## Checklist
- [x] Audit existing dictionary/array APIs and compare the PLRM operator contract.
- [x] Add and register `dictstack`.
- [x] Add success coverage for order, prefix length, shared storage, and non-mutation.
- [x] Add type, access, insufficient-capacity, and operand-stack atomicity coverage.
- [x] Archive implementation status and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; actual execution output is not available in this environment.
- [x] Inspect CI job steps; both workflows failed with empty step lists, so no test command is evidenced.

## CI inspection record
- Go CI run `50347460047` (job `test`) failed with an empty `steps` list.
- Runner Diagnostic run `50347459854` (job `Go validation on ubuntu-slim`) failed with an empty `steps` list.
- Neither job exposed an executed validation step. gofmt, focused VM tests, and `go test ./...` remain unverified; runner failures do not block subsequent increments.

## Validation policy
Do not claim test success without actual command output. GitHub Actions runner failures with missing/empty steps are infrastructure failures and do not block the next development increment.
