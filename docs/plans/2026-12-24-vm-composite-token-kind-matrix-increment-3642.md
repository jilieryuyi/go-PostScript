# Increment 3642 — VM composite token kind classification matrix

- [x] Audit the composite opener/closer mapping used by `scanOneToken`.
- [x] Add exhaustive coverage for all 256 values of the uint8-backed `lexer.Kind`.
- [x] Assert exact Array/Procedure/Dictionary opener-to-closer mappings and reject every other kind.
- [x] Assert the closing-token predicate recognizes only the three matching closing kinds.
- [x] Reuse `vm/vm_test.go`; no production change and no new test file.
- [x] User reports `go test ./... -json -timeout=300s` passed completely on current main; CI ignored.
- [x] User reports `go test ./... -json -timeout=300s` passed completely on current main.
- **Status: VERIFIED / 100%. CI ignored.**
