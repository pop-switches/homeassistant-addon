#!/bin/bash
# Squash trunk onto main as a single commit.
#
# `git merge --squash` drops ancestry, so after the first promotion the
# merge-base is stale and it conflicts. Instead copy trunk's tree onto main and
# keep the two files main owns (version and changelog).
set -euo pipefail

CONFIG=smart-switches/config.yml
CHANGELOG=smart-switches/CHANGELOG.md

git fetch origin trunk
TRUNK_SHA=$(git rev-parse origin/trunk)

# Where the last promotion stopped
LAST=$(git log main --format='%(trailers:key=Promoted-From,valueonly)' | grep -m1 . || true)
if [[ "$LAST" == "$TRUNK_SHA" ]]; then
  echo "trunk already promoted"
  exit 0
fi

if [[ -n "$LAST" ]] && git cat-file -e "${LAST}^{commit}" 2>/dev/null; then
  RANGE="${LAST}..${TRUNK_SHA}"
else
  RANGE="${TRUNK_SHA}"
  echo "::notice::No previous promotion found, using full trunk history for the message"
fi

VERSION_LINE=$(grep -m1 '^version:' "$CONFIG")
cp "$CHANGELOG" /tmp/CHANGELOG.md

git rm -rfq --ignore-unmatch .
git checkout "$TRUNK_SHA" -- .
cp /tmp/CHANGELOG.md "$CHANGELOG"
VERSION_LINE="$VERSION_LINE" awk '!done && /^version:/ { print ENVIRON["VERSION_LINE"]; done=1; next } { print }' "$CONFIG" > /tmp/config.yml
cp /tmp/config.yml "$CONFIG"
git add -A

if git diff --cached --quiet; then
  echo "no changes to promote"
  exit 0
fi

SUBJECTS=$(git log --no-merges --format='%s' "$RANGE" | head -n 50)
COUNT=$(printf '%s\n' "$SUBJECTS" | wc -l)
if [[ "$COUNT" -eq 1 ]]; then
  MESSAGE="$SUBJECTS"
else
  MESSAGE="Promote ${COUNT} commits from trunk"$'\n\n'"$(printf '%s\n' "$SUBJECTS" | sed 's/^/* /')"
fi

git commit -q -m "$MESSAGE" -m "Promoted-From: ${TRUNK_SHA}"
git push origin HEAD:main
