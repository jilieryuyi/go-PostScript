# Increment 1161 — CI manual-dispatch recovery runbook

- Branch: `main`
- Baseline HEAD: `1aa1059dc0619f65487f6f0883771903948029b6`
- Scope: provide an operator recovery path for the stalled automatic Actions runs, since the connected GitHub integration cannot dispatch workflows.

## Tasks
- [x] Archive this plan before writing the runbook.
- [x] Re-read all three workflow definitions and confirm their exact workflow names and `workflow_dispatch` triggers.
- [x] Confirm the focused Parser/Lexer Coverage workflow is manual-only and produces separate package profiles plus a 100% enforcement result.
- [x] Check GitHub's public status page; it currently reports Actions operational, so do not claim a confirmed platform-wide incident.
- [x] Document safe manual dispatch steps and evidence to collect if the newly dispatched runs remain queued.
- [ ] Have an authorized repository operator manually dispatch Go CI and Runner Diagnostic from the Actions UI.
- [ ] If needed, dispatch Parser and Lexer Coverage to obtain the missing coverage profiles.
- [ ] Analyze actual logs and coverage; continue source/test changes from concrete failures or uncovered statements.

## Runbook
1. Open the repository's Actions tab.
2. Select **Go CI**, choose branch `main`, and click **Run workflow**. This runs formatting, the full test suite, Lexer/Parser coverage enforcement, race, fuzz, and vet.
3. Select **Runner Diagnostic**, choose branch `main`, and click **Run workflow**. Its first step reports whether a hosted runner actually starts.
4. If only coverage artifacts are needed, select **Parser and Lexer Coverage** and dispatch it on `main`. Download the `parser-lexer-coverage` artifact and inspect `lexer.cover` and `parser.cover`.
5. Record the new run IDs, created timestamps, status, job allocation, and first-step logs. If jobs remain queued before the first step, retain the evidence and escalate through GitHub Support / repository administration rather than changing application code or weakening checks.

Do not create an empty source commit just to generate workflow events. Do not treat a queued run as a passing test. Preserve the 100.0% statement-coverage gates.

## Status
Runbook committed. Manual dispatch and all runtime validation remain pending because they require an authorized operator action in the GitHub Actions UI, which is not exposed by the connected GitHub tool set.
