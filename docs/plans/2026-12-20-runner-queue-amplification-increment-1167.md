# Increment 1167 — Stop diagnostic workflow queue amplification

- Branch: `main`
- Baseline HEAD: `b43c277405fba7ca039b17adcbd7f21ce23aa6aa`

## Evidence
- [x] Actions API reports 131 queued workflow runs for `main`, overwhelmingly Runner Diagnostic.
- [x] The latest diagnostic runs are queued without runner steps/logs; Go CI has a pending run with zero jobs.
- [x] Runner Diagnostic currently triggers on every push and pull request touching Go/workflow files, while the canonical Go CI already runs automatically.

## Plan
- [x] Changed Runner Diagnostic to manual dispatch only, retaining it as an on-demand runner-pool diagnostic.
- [x] Kept canonical Go CI automatic on push/PR; its tests, race, fuzz, vet, and 100.0% coverage gates are unchanged.
- [x] Re-read the committed workflow and verified `workflow_dispatch` is its only trigger.
- [ ] Recheck Actions queue counts and latest run states.
- [x] Recorded the queue evidence and mitigation in the development docs.

## Rationale
The diagnostic workflow duplicates automatic execution triggers already covered by canonical Go CI. Under sustained runner starvation, each development push adds another queued diagnostic run. Making the auxiliary diagnostic opt-in prevents further queue amplification while preserving the ability to dispatch it manually when needed.

## Validation
- Go CI remains automatic and unchanged.
- Runner Diagnostic retains `workflow_dispatch`.
- No quality gate is removed or weakened.
- Runtime test/coverage claims require actual completed Actions jobs.
