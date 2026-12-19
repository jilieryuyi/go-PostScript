# Increment 1167 — Stop diagnostic workflow queue amplification

- Branch: `main`
- Baseline HEAD: `b43c277405fba7ca039b17adcbd7f21ce23aa6aa`

## Evidence
- [x] Actions API reports 131 queued workflow runs for `main`, overwhelmingly Runner Diagnostic.
- [x] The latest diagnostic runs are queued without runner steps/logs; Go CI has a pending run with zero jobs.
- [x] Runner Diagnostic currently triggers on every push and pull request touching Go/workflow files, while the canonical Go CI already runs automatically.

## Plan
- [ ] Change Runner Diagnostic to manual dispatch only, retaining it as an on-demand runner-pool diagnostic.
- [ ] Keep canonical Go CI automatic on push/PR and preserve all test, race, fuzz, vet, and 100.0% coverage gates.
- [ ] Verify workflow YAML and trigger configuration after commit.
- [ ] Recheck Actions queue counts and latest run states.
- [ ] Record evidence and status in development docs.

## Rationale
The diagnostic workflow duplicates automatic execution triggers already covered by canonical Go CI. Under sustained runner starvation, each development push adds another queued diagnostic run. Making the auxiliary diagnostic opt-in prevents further queue amplification while preserving the ability to dispatch it manually when needed.

## Validation
- Go CI remains automatic and unchanged.
- Runner Diagnostic retains `workflow_dispatch`.
- No quality gate is removed or weakened.
- Runtime test/coverage claims require actual completed Actions jobs.
