# Increment 6039 — validate direct PDF stream lengths

## Scope

Prevent the PDF reference test helper from silently treating indirect /Length references as direct byte counts.

## Changes

- Replace permissive formatted scanning of /Length values with an explicit non-negative integer parser.
- Reject indirect references, negative/fractional values, missing values, malformed key delimiters, and integer overflow.
- Cover valid /Length entries before and after /Filter, plus invalid dictionary forms.

## Validation

Pending user-local execution:

```sh
go test ./render -run '^(TestPDFDirectStreamLengthForReferenceTest|TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1
```

The root debug.log remains the historical Increment 6005 run; no local pass is claimed.

