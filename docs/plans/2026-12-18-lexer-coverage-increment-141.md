# Lexer error recovery state and byte-position boundaries — increment 141 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L141-01 | Audit scanner error consumption and existing error-position coverage | Completed | Confirm which malformed scanners consume through invalid byte, terminator, or EOF |
| L141-02 | Test Next state after recoverable malformed hex / ASCII85 input | Completed | Following Next begins at the scanner's actual consumed offset; no false token loss |
| L141-03 | Test repeated EOF after unterminated ASCII85 / string errors | Completed | EOF remains stable after scanner reaches end of input |
| L141-04 | Test UTF-8 byte-oriented columns and token source spans | Completed | Offsets and columns follow byte-oriented lexer contract |
| L141-05 | Reuse lexer/lexer_test.go and archive plan/status/log/coverage | Completed | No new test file |
| L141-06 | Run gofmt, focused tests, full suite, and coverage gate | Pending | Record only actual command results |

## Verification boundary

No Go command has been executed for this increment at planning time. CI failures without usable job steps/logs do not establish source-test failures. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

## Verification update

Go CI Run 50301064573 (#1672), Job 155154912324, and Runner Diagnostic Run 50301064576 (#1286), Job 155154911663, both completed with failure but returned no steps and no logs_url. Both workflows target test commit `ac3155ef9cc4603c70ffa882635ce422bf0fe367`. This does not establish a Go test failure. gofmt, focused Lexer tests, `go test ./...`, and coverprofiles were not executed in the available environment.

Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.

