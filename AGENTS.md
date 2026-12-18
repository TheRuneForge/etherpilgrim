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
2. During Draft, work iteratively. After intermediate commits, run focused checks when they provide useful feedback; do not repeatedly run expensive full suites while further implementation commits are planned. Before handing the PR to Ready for review, stop implementation and perform one complete final review and validation of the exact final PR state. This is mandatory and consists of the following distinct activities; passing automated checks does not replace either review:

   - **Explicit code review:** Review the complete PR diff, every changed code/configuration file, and the surrounding implementation needed to understand its behavior. Assess correctness, control flow, edge cases, error handling, API and data-contract compatibility, architecture, maintainability, performance/resource use, and regression risk. Trace affected callers, consumers and workflows where relevant. Identify and resolve actionable defects; do not treat a clean test run as proof that the code has been reviewed.
   - **Explicit security review:** Perform a security-focused review of the changed code and affected execution paths. Assess relevant trust boundaries and attack surfaces, including authentication and authorization, input validation, injection, unsafe parsing/deserialization, path and command handling, secrets and sensitive-data exposure, cryptography, permissions, network access, dependency and supply-chain risk, and CI/workflow security. Trace data from untrusted sources to sensitive operations and verify security controls in context. Record findings and their disposition. Automated scanners support this review but do not replace it.
   - **Complete technical validation:** Review the entire PR diff and run the repository's complete applicable validation, not merely checks limited to changed files: all project test suites, formatting, lint, type checks, builds, and configured static-analysis, security, dependency, secret and other required scans. Include repository-wide checks where the project defines them. Run every configured security/code-analysis scanner required by the repository; do not imply that an unconfigured tool was run or that automated scanning alone constitutes the security review.

   Avoid duplicate execution only when an authoritative command demonstrably includes the same check. Record the scope and outcome of the code review and security review, the exact commands and results for automated checks, and all findings, fixes, accepted risks or blocked items. Any subsequent code or configuration change invalidates the reviews and final validation and requires all affected review and validation activities to be repeated before Ready.
3. Do not use GitHub Actions, hosted CI, external code-scanning services or review bots to debug, iterate or discover defects. Do not request external reviews while Draft. If a platform runs a check automatically, do not use that run as a debugging loop.
4. If a required final-validation check, tool, permission or data source is unavailable, report exactly what could not be checked and why. Continue with independent checks that remain useful, but do not mark the PR Ready while a required check is blocked or unperformed. Use an alternative only when it provides materially equivalent evidence, explain the substitution, and record its result. Only the owner may explicitly waive a required check.
5. Mark the PR Ready for review only after implementation is complete and the complete final validation described above has passed on the exact current PR head. Do not mark it Ready merely to start, rerun or troubleshoot external checks. At this handoff, the author's implementation and debugging work must be finished; external review and CI are an independent final quality gate, not a debugging loop.
6. After Ready, allow configured external human reviews and required CI or code-scanning checks to run against the current PR head. Results from an older commit are historical context, not validation of the current head.
7. If an external review or required check identifies a finding that needs a code change, return the PR to Draft before editing. Fix the finding, use focused checks during the fix if useful, then repeat the complete final validation on the new PR head before marking it Ready for fresh external review and checks. Do not push changes while the PR is Ready.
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
