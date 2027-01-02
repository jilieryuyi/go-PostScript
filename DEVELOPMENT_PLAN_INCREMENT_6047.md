# Development Plan Increment 6047

## Focus
Strengthen PDF stream-boundary validation against real parser behavior before expanding PDF reference conversion coverage.

## Work
- Exercise the production PDF resource-object validator with LF, CRLF, and CR stream terminators.
- Reject missing stream EOL markers and unexpected bytes between the declared payload and the end-of-line marker.
- Keep same-name EPS/PDF reference conversion validation as the broader project priority.

## Validation
Run the focused render tests locally; do not treat stale root debug logs or CI results as current validation.
