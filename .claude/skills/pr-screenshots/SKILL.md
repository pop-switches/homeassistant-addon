---
name: pr-screenshots
description: Use when a pull request changes the UI and its description needs screenshots. Captures them from the local stack and embeds them in the PR body without leaving image files on main.
---

# Adding screenshots to a PR

GitHub only renders an image from a URL, and its web upload has no REST API. This skill
gets a stable URL by committing the images to the PR branch, then removing them in the
next commit. The PR is squash-merged, so the add and the remove cancel out and `main`
never receives image files.

## 1. Capture

- Start the stack with `make dev` (see `CLAUDE.md`). It serves the site at
  `http://127.0.0.1:8124` with mock Home Assistant data. Stop it when done.
- Capture with Playwright (`require('playwright')`, Chromium is preinstalled), at
  `deviceScaleFactor: 2` and about 1280x900. Write to `/tmp/pr-screenshots/`, not the repo.
- For changes to existing UI, take before and after shots. Cover every state the change
  affects (tabs, modals, empty and long content).
- Look at each image before using it. Confirm the page is styled and shows the intended state.
- Keep each file under about 500 KB.

## 2. Commit the images, then remove them

On the PR branch (never on `main`):

1. Copy the PNGs to `docs/pr-screenshots/<topic>/<name>.png`.
2. `git add` them and commit: `Add PR screenshots (temporary)`. Record this commit's SHA as `IMG_SHA`.
3. `git rm -r docs/pr-screenshots/<topic>` and commit: `Remove PR screenshots`.
4. Push both commits in one push. Do not squash or reorder them locally.

## 3. Embed in the PR body

Add a `## Screenshots` section with one markdown image per file. The URL form is:

```
![Edit modal, Basic tab](https://raw.githubusercontent.com/pop-switches/homeassistant-addon/<IMG_SHA>/docs/pr-screenshots/<topic>/<name>.png)
```

- Always use the commit SHA, never a branch name. The branch is deleted on merge, the
  commit stays reachable through the PR's head ref.
- For before/after, use a two-column table.
- Update the body with `gh api -X PATCH repos/pop-switches/homeassistant-addon/pulls/<n> -F body=@<file>`.
  Keep the attribution lines at the top of the body.
- Check one URL with `curl -sI <url>`: expect `200` and `image/png`.

## Rules

- Never leave image files in the final diff. The last commit on the branch must not
  contain `docs/pr-screenshots/`. Check with `git diff origin/main --stat`.
- For more screenshots later, add a new add-commit and remove-commit pair, and append to the body.
- If the PR has already merged, open a new PR instead of editing the old one.

## If `gh pr` works (outside the Claude Code sandbox)

gh 2.99.0 or newer can upload images itself, with no commits:
`gh pr edit <n> --body-file body.md --attach /tmp/pr-screenshots/after.png`.
A local path already in the body (for example `![After](/tmp/pr-screenshots/after.png)`)
is rewritten to the hosted URL. In the sandbox this fails, because `gh pr` uses the
GraphQL API, which is blocked there. Use the steps above instead.
