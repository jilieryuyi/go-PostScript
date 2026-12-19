# Increment 995 — ASCII85 zero-shorthand fixture correction

- [x] Reconcile validator behavior with ASCII85 grammar and existing positive cases.
- [x] Recognize that each `z` is a complete zero tuple and consecutive zero tuples are valid; `<~zz~>` decodes to eight zero bytes.
- [x] Remove `<~zz~>` from the invalid corpus and add it to `TestLexASCII85PartialTupleBoundaries`.
- [x] Keep the test change in `lexer/lexer_test.go`.
- [ ] Verify focused and full test runs in CI.

Code/test commit: `3aa8b4999ab2a9b1735711aeb5e2c636a05ebbfe`.
