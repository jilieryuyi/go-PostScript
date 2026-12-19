# Synthetic Parser token source-position fixture repair — Increment 943

## Evidence

Go CI #2881/#2882 logs still show:
- `FuzzParserDictionaryBOSOperandsPreserveOrder` rejects generated streams because its shared appendToken helper advances the source offset for EOF, giving EOF a non-zero-width span.
- `FuzzParserCompositeDepthBoundaries` appends closing delimiters in token-stream order (inner to outer) but assigns offsets based on descending nesting index, creating overlapping/backward source intervals before the parser reaches its depth checks.
- Similar EOF construction patterns should be audited in the Parser fuzz fixtures without weakening production validation.

## Scope

- Fix the shared token fixture helper so EOF has Start == End at the current source position and does not advance the offset.
- Fix the composite-depth fuzz fixture so closing-token offsets increase in actual token-stream order.
- Keep all tests in existing `parser/parser_test.go`; no new test files.
- Do not relax source-order, EOF-span, or structural validation in production code.

## Checklist

- [x] Inspect CI logs and locate deterministic fixture construction defects.
- [x] Archive plan before implementation.
- [ ] Fix EOF helper span.
- [ ] Fix close-token source offsets in composite-depth fuzz test.
- [ ] Update plan/status/log and inspect CI for latest main.

## Acceptance

Generated fuzz seed streams use zero-width EOF and monotonically ordered source spans; parser validation remains strict. Broader BOS object metadata, reference error precedence, and depth fuzz assertions remain separate work.
