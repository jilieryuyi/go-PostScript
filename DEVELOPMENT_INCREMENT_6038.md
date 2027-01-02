# Increment 6038 — accept PDF stream line-ending variants

## Scope

Make the test-only PDF page content stream decoder compatible with the three end-of-line conventions permitted around PDF stream keywords.

## Changes

- Recognize LF, CRLF, and CR line endings after the `stream` keyword.
- Locate the stream dictionary boundary independently of the line-ending width so direct `/Length` and `/Filter` entries are read from the correct bytes.
- Exercise both plain and FlateDecode streams with all three line-ending forms.

## Validation

Pending user-local execution:

```sh
go test ./render -run '^(TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1
```

The available root `debug.log` still contains only the historical Increment 6005 run; no local pass is claimed.

## Commit status

Implementation, focused regression, and development records are committed directly to `main`.
