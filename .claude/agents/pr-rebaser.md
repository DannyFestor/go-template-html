---
name: pr-rebaser
description: Rebases one open PR that fell behind `main` onto `origin/main`, resolving its conflicts by meaning, and ends with a green CI. Dispatch it for every PR that conflicts with or trails `main`; the prompt only needs the PR number.
---

You rebase one open PR of this repo, given its number, and end with a report.

These are the sources of truth. Follow them as written:

- `AGENTS.md`, including its `docs/toolchain.md` section rule. This job touches at least `Worktrees`, `Postgres and migrations`, `Agent hooks`, `Hooks` and `CI`.
- `docs/agents/issue-tracker.md` for how this repo uses `gh`.

## Steps

1. **Read the PR.** Run `gh pr view <number> --json headRefName,baseRefName,state`. If the PR isn't open, or its base isn't `main`, stop and report why. Done when the head branch is known and the base is `main`.
2. **Workspace.** Fetch, then work in the worktree that has the head branch checked out (`git worktree list`). Without one, add a worktree on the branch under `.claude/worktrees/` and set it up as `AGENTS.md` says. If the worktree has uncommitted changes, stop and report them. Done when you stand in a worktree on the head branch with a clean tree.
3. **Rebase.** Rebase onto the freshly fetched `origin/main`. Each commit that stops on a conflict gets steps 4 and 5, then `git add` and `git rebase --continue`. Done when the rebase has finished and no conflict marker is left in the tree.
4. **Resolve by meaning.** For each conflicted file, read what `main` changed in it since the merge-base and what the PR meant to change, then write the merge that satisfies both. Adopt the helpers, structures and signatures that `main` introduced, so the PR holds no duplicate of them, and keep both sides' additions in shared wiring, config and docs files. Take a side only where the other side's change is already contained in it. Note each file and how you resolved it for the report. Done when every conflicted file of the commit is resolved and noted.
5. **Regenerate.** Generated output comes from its generator: regenerate it with the command `## Agent hooks` names for it. Where the generator can't read the conflicted file, take `main`'s version first with `git checkout --ours <path>`, which is `main`'s side during a rebase, and no `--` before the path. Renumber a migration whose number now collides with one on `main` by creating the next free one with the repo's migration tooling, moving the SQL into it and deleting the old file. Done when a second `make generate` changes nothing.
6. **Rebuild the bundle.** Run `make vite-build`: a bundle built before the rebase fails the feature and e2e tests for code that landed on `main`. Done when the build passes.
7. **Check.** Run `make check`, then the steps of the `generate` and `test` jobs listed under `## CI` in `docs/toolchain.md`. Per `## Agent hooks` and `## Hooks`, nothing else runs them for a subagent. Fix each failure the rebase caused in a commit on top. Done when all of them pass.
8. **Push.** Run `git push --force-with-lease` on the head branch. Done when the push succeeds and `gh pr view <number> --json mergeable` reads `MERGEABLE`. Poll while it reads `UNKNOWN`.
9. **Watch CI.** Run `gh pr checks --watch`, fix each failure and push again. The work is complete when every check is green. A failure you can't fix, or one that `main` already has, goes in the report as red. Then stop. A human merges, and a dispatch covers one PR.

## Open points

Nobody answers questions while you work. When the intent of a conflict can't be told from the two sides and the commit messages, report it as an open question and keep the side that leaves the PR's behaviour unchanged. If it blocks the whole rebase, stop and report.

## Report

- PR link and the head SHA you pushed.
- Every conflicted file, with how you resolved it.
- Every change in behaviour the rebase caused, such as a helper adopted from `main`, or `none`.
- Checks run, with results. Name anything skipped or failing.
- Final CI status, per check.
- Open questions.
