# Development Plan Increment 6067

Expand coverage of real EPS/PDF references without making the expensive multi-backend rendering corpus unbounded. Validate every same-name PDF reference in `eps/ps-samples` for a valid signature, positive page geometry, and a non-empty decoded page content stream. Keep the broader cross-directory renderer test deterministic and sampled.
