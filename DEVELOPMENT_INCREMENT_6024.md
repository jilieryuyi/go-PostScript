# Increment 6024 — Validate PDF text clipping winding rules

## Change

The native PDF text serializer previously emitted W* only for ClipEvenOdd and treated every other clipping rule as W. That silently converted invalid enum values into nonzero winding, even though PDF vector paint operations and the SVG text backend reject unsupported clipping rules.

The text serializer now accepts only graphics.ClipNonZero and graphics.ClipEvenOdd for every active text clip path and returns ErrInvalidOptions for any other value before serializing text content.

## Regression coverage

- Invalid rule values 2 and 255 are rejected by pdfContentOrdered.
- Rejected text clipping operations produce no partial content.
- A valid even-odd text clip still serializes the PDF W* operator.

## Validation

Pending local execution:

    go test ./render -run '^TestPDFText(RejectsInvalidClipRules|PreservesEvenOddClipRule)$' -count=1

The repository-root debug.log available when this increment was prepared contains only Increment 6005 results and is not evidence for this change.
