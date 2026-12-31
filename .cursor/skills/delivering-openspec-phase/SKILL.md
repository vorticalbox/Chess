---
name: delivering-openspec-phase
description: Use when implementing, fixing, or shipping one OpenSpec phase in this chess repo, when the user asks to build with sub-agents, or when a phase is ready to plan, review, implement, dispute findings, and open a pull request.
---

# Delivering an OpenSpec phase

Coordinate one OpenSpec phase with sub-agents. The parent agent owns sequencing, integration, verification, and the pull request. Sub-agents do the planning, reviews, disputes, and implementation slices.

`AGENTS.md` still wins: one phase at a time, full spec read before coding, stop after the phase for user review, and the inviolable architecture rules.

## When to use

- Implementing the next unfinished OpenSpec phase
- Fixing a phase that failed review or tests
- The user asks to plan, implement, review, or ship with sub-agents

Do not use this skill to start a later phase while an earlier phase is incomplete. Do not skip the post-phase stop for user review.

## Parent rules

1. Use `CreateAgent` for every sub-agent step. Prefer `subagent_type: explore` for read-only plan/review/dispute work. Use a general agent for implementation and fixes.
2. Assign models as follows:
   - Pass `model: "composer-2.5"` for implementation slices (stage 4) and code-fix agents (stage 7), including later fixes after a failed review or test run.
   - Omit `model` so the sub-agent inherits the parent model for planning, plan review, plan fixes, implementation review, and dispute.
3. Give every sub-agent a complete brief: repo path, active phase, files it must read, what it may change, what it must not change, and the exact report format.
4. Shared checkout: agents that edit in parallel MUST use a git worktree (`git worktree add`). Read-only agents may share the checkout.
5. Never let a sub-agent start the next OpenSpec phase, commit secrets, or mutate the real SQLite database.
6. Integrate work yourself. Do not trust a sub-agent report without checking the diff and the relevant tests.

## Workflow

Run these stages in order. Do not start implementation until the plan review findings are fixed.

### 1. Plan

Launch one plan sub-agent. Omit `model` so it inherits the parent model.

It must read:

- `AGENTS.md`
- `openspec/config.yaml`
- `openspec/ui-design.md` if the phase touches React UI (Phases 4–11)
- the active phase `proposal.md`, `design.md`, `tasks.md`, and every `specs/*/spec.md`

It returns a written implementation plan: task order, file map, parallel slices with no overlapping files, test plan, and OpenSpec requirements each slice satisfies. It does not edit code.

### 2. Review the plan against OpenSpec

Launch one review sub-agent with the plan and the same spec files. Omit `model` so it inherits the parent model.

It reports only gaps, contradictions, missing tasks, architecture-rule violations, and untestable requirements. Each finding needs: severity (`blocker` / `major` / `minor`), spec citation, and the required correction.

### 3. Fix plan issues

Launch one fix sub-agent to correct the plan. Omit `model` so it inherits the parent model. If the finding is a spec bug rather than a plan bug, the parent decides: fix the spec only when the user asked for spec work; otherwise keep the spec and change the plan.

Re-run stage 2 if any `blocker` or `major` finding was fixed. Continue only when no `blocker` remains.

### 4. Implement in parallel

Split the approved plan into as many independent slices as the work allows. Launch one implementation sub-agent per slice, in parallel, each with `model: "composer-2.5"`.

Each implementation agent:

- works in its own worktree on a slice branch
- implements only its assigned files and tests
- follows the phase spec and `AGENTS.md`
- reports files changed, tests run, and leftover risks

The parent merges the slice branches into the phase branch, resolves conflicts, and runs the verification suite from `AGENTS.md` once the Phase 0 scaffold exists:

```bash
go vet ./...
go test -race ./...
npm run typecheck
npm test
npm run build
```

If a slice is blocked on another slice, run those slices in dependency order instead of forcing false parallelism.

### 5. Review the implementation

Launch one review sub-agent against the merged diff and the phase spec. Omit `model` so it inherits the parent model.

It reports findings with severity, file/line, spec citation, and why the code fails the spec or tests. Ignore nits that do not affect correctness, architecture rules, or the phase checklist.

### 6. Dispute each major finding

For every `blocker` or `major` finding, launch one dispute sub-agent. Run these in parallel. Omit `model` so each dispute agent inherits the parent model.

Each dispute agent tries to disprove that one finding using the spec, the diff, and tests. It returns `upheld` or `dismissed` with evidence. The parent keeps only upheld findings. Dismissed findings are dropped.

### 7. Fix upheld findings

Launch one or more fix sub-agents for the upheld findings, each with `model: "composer-2.5"`. Independent fixes may run in parallel in worktrees. The parent merges, re-runs verification, and repeats stages 5–7 if new `blocker` or `major` findings appear.

Stop the loop after two full review/dispute/fix cycles if the same finding keeps returning. Report the remaining issue instead of looping forever.

### 8. Open the pull request

When verification passes and no upheld `blocker` remains:

1. Commit on the phase branch
2. Push the branch
3. Open or update the pull request with `ManagePullRequest`
4. Stop for user review before starting the next phase

The PR body must name the phase, list completed `tasks.md` items, note verification results, and call out any dismissed findings.

## Sub-agent report format

Ask every sub-agent to end with:

```text
STATUS: done | blocked
FINDINGS: none | list
FILES: none | list
TESTS: commands and results
RISKS: none | list
```

## Common mistakes

- Implementing before the plan review is clean
- Letting parallel agents edit the same files on one checkout
- Running implementation or code-fix agents on the parent model instead of `composer-2.5`
- Passing `composer-2.5` to plan, review, dispute, or plan-fix agents
- Treating a dismissed finding as still open
- Opening the PR before the verification suite
- Starting the next OpenSpec phase in the same run
