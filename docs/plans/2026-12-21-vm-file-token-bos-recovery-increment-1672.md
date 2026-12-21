# Increment 1672 — VM file-token recovery after malformed BOS

Date: 2026-12-21
Branch: `main`
Base: `60fe976afca42b8bf87793ada2d10d9d96dce52c`

## Goal
Verify that the VM-level `token` file operator can continue reading after a malformed BOS sequence without losing the original file operand or closing the stream.

## Scope
- Extend the existing undefined-BOS-type integration test in `vm/vm_test.go`.
- Keep the seven undefined type codes and both executable-bit states in the existing table.
- After the expected error, invoke `token` again on the same file and assert the following PostScript name is decoded.
- Do not add a new test file or helper.

## Checklist
- [x] Confirm the existing test already covers 14 undefined-type/executable-bit combinations and checks the stream remains open.
- [x] Replace the raw-byte probe with a second VM `token` invocation that verifies recovery and stack shape.
- [x] Assert the original file operand remains intact, the following name is returned, the success flag is true, and the file stays open.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile the latest hosted CI run; fix evidenced failures and continue.

## Guardrails
- Tests remain grouped in `vm/vm_test.go`; no per-case files.
- Do not claim tests passed until a runner reports success.
- Avoid pushing intermediate commits that cancel the current-HEAD CI run; this increment is one atomic commit.
