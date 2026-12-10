#!/bin/bash
# Merge trunk into main with a merge commit.
#
# main owns smart-switches/config.yml's version line and CHANGELOG.md; trunk
# never edits them, so the merge doesn't conflict.
set -euo pipefail

git fetch origin trunk

if git merge-base --is-ancestor origin/trunk HEAD; then
  echo "trunk already promoted"
  exit 0
fi

SUBJECTS=$(git log --no-merges --format='%s' HEAD..origin/trunk | head -n 50)
COUNT=$(printf '%s\n' "$SUBJECTS" | wc -l)
if [[ "$COUNT" -eq 1 ]]; then
  MESSAGE="$SUBJECTS"
else
  MESSAGE="Promote ${COUNT} commits from trunk"$'\n\n'"$(printf '%s\n' "$SUBJECTS" | sed 's/^/* /')"
fi

if ! git merge --no-ff origin/trunk -m "$MESSAGE"; then
  git merge --abort || true
  echo "::error ::Merging trunk into main conflicted. Resolve it on trunk (merge main into trunk)."
  exit 1
fi

git push origin HEAD:main
