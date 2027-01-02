# Development Plan Increment 6048

## Focus
Exercise PDF stream-boundary rules at the color-space lookup decoder itself, not only through the outer PDF resource validator.

## Work
- Add direct decoder coverage for LF, CRLF, and CR end-of-stream separators.
- Reject missing EOL and bytes inserted between the declared payload and endstream.
- Preserve byte-exact lookup payloads and continue prioritizing real EPS/PDF reference conversions.
