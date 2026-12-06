---
name: github-workflow
description: Use before any Git or GitHub work in Punos, including reviewing changes, branching, committing, pushing, opening or merging a PR, and branch cleanup.
---

# Git and GitHub in Punos

## Review and branches

Leave edits unstaged for the owner's VS Code review. Stage or commit when the owner requests that step. Before switching branches, tell the owner which branch you are moving to.

Use one numbered work branch per PR (`up-1`, `up-2`, and so on). Choose the next unused number, accounting for previously merged PRs. Start from current `main`. When updating local `main` from its upstream, switch to `main` before pulling.

## Commit

1. Review the diff and run `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test ./...`. The formatting check should print nothing. Report any failed or skipped checks. For gameplay or UI changes, also exercise the affected behavior.
2. Verify the effective author identity uses the owner's GitHub noreply address. Scope staging to the requested changes and review the staged diff.
3. Write a short imperative subject and a body explaining what changed and why. Save the message in a temporary UTF-8 file outside the working tree and run `git commit -s -F <file>`. Prefer a new commit for follow-up fixes. Keep verification and signing hooks enabled.
4. Show the recorded subject and full body, including the sign-off. A commit request ends here. Push, open a PR, merge, or publish a release only when the owner authorizes the corresponding action.

## Pull requests and cleanup

Use a descriptive PR title suitable for the squash commit on `main`. Explain the change, motivation, verification, and any open issue in the body. Write the body to a temporary file and pass it with `gh pr create --body-file <file>`.

Use squash merges. Check the PR's actual review and check status. If a rule blocks the merge, report the rule to the owner. Bypassing a rule requires explicit authorization for that bypass on that PR.

After a squash merge, verify the merged PR's recorded head SHA matches the work branch tip before removing the completed branch. Check for local work and later remote commits. Leave other contributors' branches alone. Announce the switch back to `main`, update it, and start the next numbered branch when work resumes.
