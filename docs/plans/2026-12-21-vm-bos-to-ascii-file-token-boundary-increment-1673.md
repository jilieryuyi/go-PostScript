# Increment 1673 — VM file-token BOS-to-ASCII boundary

Date: 2026-12-21
Branch: `main`
Base: `ee3bf8f2eab284d704b6f6d43a046bda8d359cf7`

## Goal
Prove that a successful BOS file-token read stops exactly at the binary sequence boundary and leaves the immediately following ASCII PostScript object available to the next `token` invocation.

## Scope
- Extend `vm/vm_test.go` beside the existing BOS file-token integration tests.
- Cover four BOS token variants (big/little endian and native-real variants) with both normal and extended headers.
- Invoke the VM `token` operator twice on the same file, checking the BOS wrapper and then the following literal name.
- Keep tests in the existing VM test file; add no helper or standalone test file.

## Checklist
- [x] Confirm existing tests only probed the byte after BOS with `readStreamByte`; this increment upgrades the check to the public VM `token` operation.
- [x] Add a matrix for four BOS variants × two header forms.
- [x] Assert the first token's decoded integer root and the second token's literal name plus success flag.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates through hosted CI.
- [ ] Reconcile hosted CI results and fix evidenced failures.

## Guardrails
- Reuse `vm/vm_test.go`; avoid new files for one module's test cases.
- Do not claim tests passed without runner evidence.
- Keep the commit atomic so CI is not repeatedly canceled by intermediate pushes.
