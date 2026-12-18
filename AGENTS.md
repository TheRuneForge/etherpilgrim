# AGENTS.md

## Scope and authority

This is the repository's sole instruction file for AI agents. Other documentation describes the project; it does not add to or override these instructions.

Follow the owner's instructions and the scope of the current task. Do not introduce unrelated changes, tools, services or policy.

## Working principles

- Verify facts against repository contents, official documentation or command output. Do not guess.
- Inspect the complete change and the surrounding code, configuration and workflows needed to understand its effects.
- Prefer simple, maintainable solutions that minimize ongoing compute, CI runs and maintenance.
- Use local or owner-controlled tools for implementation and validation. Run checks relevant to the change and its affected dependencies.
- Do not create unnecessary pull requests, commits, CI runs or review requests.
- Report unavailable tools, permissions and checks accurately. Never claim a check was run or passed when it was not.

## Commits

- Use Conventional Commits with an imperative subject of at most 72 characters.
- Prefer one coherent commit and keep configured commit signing enabled.

## Pull requests

1. Open changes as Draft pull requests. Draft is the implementation and author-validation phase.
2. While Draft, review the complete proposed change and run the applicable checks available in the local or owner-controlled environment. Choose checks according to the change and its impact. Do not require unrelated repository-wide scans for a narrowly scoped change.
3. Do not use GitHub Actions, hosted CI, external code-scanning services or review bots to debug, iterate or discover defects. Do not request external reviews while Draft. If a platform runs a check automatically, do not use that run as a debugging loop.
4. If a relevant check, tool, permission or data source is unavailable, report exactly what could not be checked and why. Continue with independent checks that remain useful; clearly distinguish completed checks from blocked or unperformed checks. Use an alternative only when it provides materially equivalent evidence, and explain the substitution.
5. Mark the PR Ready for review only when implementation is complete and the applicable author-controlled checks have passed. Do not mark it Ready merely to start, rerun or troubleshoot external checks. A required check that remains unperformed or unresolved must be disclosed before handoff.
6. After Ready, allow configured external human reviews and required CI or code-scanning checks to run against the current PR head. Results from an older commit are historical context, not validation of the current head.
7. If an external review or required check identifies a finding that needs a code change, return the PR to Draft before editing. Fix the finding, rerun the affected author-controlled checks, and then mark it Ready for fresh external review and checks. Do not push changes while the PR is Ready.
8. Do not trigger CodeRabbit or another external review bot unless the owner explicitly authorizes that bot for that specific PR. Never bypass an owner-disabled setting or use paid, usage-based or on-demand review credits without explicit approval. A bot review is not a prerequisite unless the owner explicitly requires it.
9. Do not enable auto-merge or merge unless the owner explicitly approves that specific PR. Follow repository protections; never bypass or weaken them.
10. Keep unrelated work out of an existing PR. Do not create duplicate PRs or move unfinished work merely to avoid completing the current one.
11. Never rewrite or force-push shared branch history. If a defect is found after merge, fix it with a new corrective PR.
12. Limit iterative fix-and-push rounds to two. If findings remain after the second round, stop piecemeal changes and perform a fresh, end-to-end analysis before proposing one coherent correction or redesign. This limit does not permit leaving known findings unresolved or marking the PR Ready.

## Findings and review results

- Read and assess results relevant to the current change, including available logs, reports, comments, findings and check statuses. Check older results when they identify an unresolved issue relevant to the current work, but do not treat stale results as current validation.
- Verify findings against the actual repository state. A "resolved" or dismissed status alone is not proof that the underlying issue is fixed.
- Fix actionable findings in the code where appropriate. Do not hide, suppress, waive or downgrade findings merely to obtain a clean report.
- Classify a finding as a false positive or not applicable only when supported by specific, reproducible evidence.
- Resolve a review thread only when its finding is fixed or shown to be incorrect with evidence.
- Do not change repository settings or rulesets unless the owner explicitly asks.

## Language

- Write code, commit messages, pull requests and labels in English.
- Communicate with the owner in Swedish, briefly, and report what changed, what was verified and what remains blocked.
