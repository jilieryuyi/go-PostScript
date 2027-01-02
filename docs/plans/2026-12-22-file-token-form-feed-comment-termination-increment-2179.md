# Increment 2179 — File token Form Feed comment termination

## Finding
The PostScript Language Reference Third Edition §3.2 treats Form Feed (FF) as a comment terminator, alongside newline sequences. The Lexer already implements this rule. The VM's streaming file-token comment loop only stopped at CR or LF, so a comment beginning with `%` could incorrectly consume every later byte after FF and lose the next valid token.

## Changes
- Add FF to the file-token comment termination condition in `vm/operator.go`.
- Add a regression to the existing `vm/vm_test.go`: tokenizing `% comment\f42 tail` from a file must return integer 42 and true.
- Keep all VM operator tests grouped in `vm/vm_test.go`; no new test source file.

## Progress
- [x] Confirm normative comment termination rule and compare Lexer versus streaming file-token behavior.
- [x] Fix FF handling in the file-token comment scanner.
- [x] Add focused regression coverage.
- [ ] Run focused and full Go tests on synchronized main; CI results are intentionally ignored.

Status: source and regression committed; runtime validation pending because this GitHub-only workflow has no local Go test runner.
