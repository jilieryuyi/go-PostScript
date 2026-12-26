# Increment 4736 — logarithmic page-selection membership

- Retain the original selector ranges for output order and a sorted copy for membership lookup.
- Implement `pageSelection.contains` with binary search, reducing per-page membership checks from O(ranges) to O(log ranges).
- Add tests for arbitrary range order, selected/unselected boundaries, and unchanged caller output ordering.
- Validation: pending. The user-reported full-suite pass applies to the preceding HEAD and does not validate this increment.
