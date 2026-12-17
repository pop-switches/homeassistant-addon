---
name: pr-screenshots
description: Use when a pull request changes the UI and its description needs screenshots, and again whenever you push a further change that affects how that UI looks. Captures them from the local stack and embeds them in the PR body without leaving image files on main.
---

# Adding screenshots to a PR

**Keep them current.** Screenshots in the PR body must match the PR's latest code. Run this
skill when you first open a UI PR, and run it again (section 4) after any later push that
changes what the UI looks like, before you report that push as done. Skip it only for
pushes that cannot affect the rendered UI (tests, docs, server-only changes).

GitHub only renders an image from a URL, and its web upload has no REST API. This skill
gets a stable URL by committing the images to the PR branch, then removing them in the
next commit. The PR is squash-merged, so the add and the remove cancel out and `main`
never receives image files.

## 1. Capture

- Start the stack with `make dev` (see `CLAUDE.md`). It serves the site at
  `http://127.0.0.1:8124` with mock Home Assistant data. Stop it when done.
- Capture with Playwright (`require('playwright')`, Chromium is preinstalled), at
  `deviceScaleFactor: 2` and about 1280x900. Write to `/tmp/pr-screenshots/`, not the repo.
- Decide what to show:
  - **Adjusting something that already exists:** show a before/after comparison. Capture
    "before" from `origin/main` (for example in a `git worktree` of `main`, or before you
    make your change) and "after" from your branch, with the same viewport and the same
    data/state. `make dev` uses fixed ports, so stop one stack before starting the other. Use a two-column Before | After table in the body.
  - **Completely new functionality or an element that didn't exist:** there is nothing to
    compare, so a single picture of the new thing is enough. Don't invent a "before" of an
    empty page.
  - **Mixed:** compare the parts that changed and show the new parts on their own.
  - Cover every state the change affects (tabs, modals, empty and long content), but don't
    pad the PR with shots that show nothing new.
- Look at each image before using it. Confirm the page is styled and shows the intended state.
- Keep each file under about 500 KB.

## 2. Commit the images, then remove them

On the PR branch (never on `main`):

1. Copy the PNGs to `docs/pr-screenshots/<topic>/<name>.png`.
2. `git add` them and commit: `Add PR screenshots (temporary)`. Record this commit's SHA as `IMG_SHA`.
3. `git rm -r docs/pr-screenshots/<topic>` and commit: `Remove PR screenshots`.
4. Push both commits in one push. Do not squash or reorder them locally.

## 3. Embed in the PR body

Add a `## Screenshots` section with one markdown image per file. Every image must be written
exactly like this:

```
![Edit modal, Basic tab](https://raw.githubusercontent.com/pop-switches/homeassistant-addon/<IMG_SHA>/docs/pr-screenshots/<topic>/<name>.png)
```

Syntax rules (GitHub only renders the image when all of them hold):

1. It starts with `!`. Without it the result is a plain link, not an image.
2. The alt text between `[` and `]` is never empty. Describe what the image shows
   ("Edit modal, Basic tab"), not the file name.
3. The URL goes in parentheses, **bare**: no quotes (`"` or `'`), no angle brackets, no
   spaces, no trailing text. It is `![alt](url)`, not `![alt]("url")`.
4. It is one line, and the URL ends in `.png`.

Wrong, and why:

```
[Edit modal](https://raw.githubusercontent.com/...png)      <- missing "!": renders a link
![](https://raw.githubusercontent.com/...png)               <- empty alt text
![Edit modal]("https://raw.githubusercontent.com/...png")   <- quoted URL: broken image
```

- Always use the commit SHA, never a branch name. The branch is deleted on merge, the
  commit stays reachable through the PR's head ref.
- For before/after, use a two-column table (`| Before | After |`), one row per state. For new
  UI, a single image with a short caption is fine.
- Update the body with `gh api -X PATCH repos/pop-switches/homeassistant-addon/pulls/<n> -F body=@<file>`.
  Keep the attribution lines at the top of the body.
- Check one URL with `curl -sI <url>`: expect `200` and `image/png`.
- Before and after every body update, check the syntax. Save the body to `body.md` and run:

  ```bash
  urls=$(grep -o 'raw.githubusercontent.com' body.md | wc -l)
  ok=$(grep -oE '!\[[^]]+\]\(https://raw\.githubusercontent\.com/[^)" ]+\.png\)' body.md | wc -l)
  [ "$urls" = "$ok" ] && echo "image syntax ok ($ok)" || echo "BAD IMAGE SYNTAX: $urls urls, $ok valid"
  ```

  If it prints `BAD IMAGE SYNTAX`, fix the lines and re-check before you finish. In a
  Before | After table, put each image on its own cell, still in the same `![alt](url)` form.

## 4. Refresh after more changes

When you keep iterating on the PR:

1. Retake every "after" (or new-feature) screenshot the change affects, not only the one you
   touched last. "Before" shots come from `main` and normally don't need retaking, unless
   `main` changed the same UI. Use the same `<topic>` and file names so each image has one
   clear identity.
2. Add a new commit pair (add, then remove) with the new files, and record the new `IMG_SHA`.
   Reusing a file name is fine: URLs are pinned to a commit, so old SHAs keep working.
3. In the PR body, **replace** the existing `## Screenshots` section with URLs that use the
   new `IMG_SHA`. Do not append, and do not leave old screenshots in the body, because stale
   images mislead reviewers. If a screenshot no longer applies, delete its line.
4. Read the body back (`gh api repos/pop-switches/homeassistant-addon/pulls/<n> --jq .body`)
   and check that every image URL uses a current `IMG_SHA`.

## Rules

- Never leave image files in the final diff. The last commit on the branch must not
  contain `docs/pr-screenshots/`. Check with `git diff origin/main --stat`.
- If the PR has already merged, open a new PR instead of editing the old one.

## If `gh pr` works (outside the Claude Code sandbox)

gh 2.99.0 or newer can upload images itself, with no commits:
`gh pr edit <n> --body-file body.md --attach /tmp/pr-screenshots/after.png`.
A local path already in the body (for example `![After](/tmp/pr-screenshots/after.png)`)
is rewritten to the hosted URL. In the sandbox this fails, because `gh pr` uses the
GraphQL API, which is blocked there. Use the steps above instead.
