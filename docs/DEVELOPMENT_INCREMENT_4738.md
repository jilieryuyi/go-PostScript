# Increment 4738 — correct sparse page-selection order regression

- Corrected the test's expected output to preserve the order of ranges in `900001-900003,3,100-102,20-21`.
- Actual output was correct: the `100-102` range is emitted before `20-21`; the old expected slice incorrectly sorted those ranges numerically.
- No production code changed.
- Validation: pending user rerun of the focused test and full suite.
