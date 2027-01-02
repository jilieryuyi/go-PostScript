# Increment 1691 — Token to readline across chunked CRLF

Date: 2026-12-21
Branch: `main`
Base: `be4113760740f3d1f1aa1df784ee7d7226698a6d`

## Goal
Exercise mixed `token` → `readline` stream positioning when CRLF is delivered across separate one-byte reader chunks.

## Scope
- Feed `x\r\nZ\n` through the existing one-byte chunked terminal reader.
- Verify token consumes the CR delimiter and returns `x`.
- Verify readline then consumes the remaining LF as an empty terminated line.
- Verify the following readline returns `Z` and that the file remains open until terminal EOF is consumed.
- Keep all coverage in `vm/vm_test.go`.

## Checklist
- [x] Add chunked CRLF mixed-operator regression.
- [x] Correct fixture to contain actual CR and LF bytes.
- [x] Assert empty terminated line from the remaining LF.
- [x] Assert next line content and stream lifecycle.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI and repair evidenced failures.

## Guardrails
- Treat the two CRLF bytes as distinct stream bytes when the preceding token operator has already consumed CR.
- Do not claim local test execution without an available Go runtime.
