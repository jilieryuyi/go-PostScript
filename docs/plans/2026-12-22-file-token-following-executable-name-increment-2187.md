# Increment 2187 — BOS followed by executable ASCII name

## Diagnosis
The test input ends the composite sequence with the bare ASCII token `x `. In PostScript, an unprefixed name is executable, so the lexer correctly returns `Kind=NameKind`, `Value="x"`, and `Executable=true`. The previous assertion incorrectly expected `LiteralNameKind`, which would require a literal-name prefix such as `/x`.

## Change
Update the existing assertion in `vm/vm_test.go` to expect `NameKind` and `Executable=true`. Keep the input unchanged so this case continues to test an executable ASCII name after BOS and nested composites. No production changes and no new test files.

## Validation
- [x] Failure object fields establish the expected lexical semantics.
- [x] Corrected assertion committed to `main`.
- [ ] Focused and full Go tests pending; CI ignored.

Commit: `18918fd34d596985b40d61b510c4928d535edd63`.
