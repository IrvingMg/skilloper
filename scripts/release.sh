#!/bin/bash
# Drafts a GitHub Release for the commit at origin/main. Publishing the draft on
# GitHub creates the tag and starts the Release workflow, which builds and deploys it.
set -euo pipefail

version="${1:-}"
if ! [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Usage: make release VERSION=vX.Y.Z [NOTES='...']" >&2
  exit 1
fi

git fetch -q origin main --tags
if [ "$(git branch --show-current)" != "main" ] || ! git diff --quiet HEAD; then
  echo "Release from a clean main branch." >&2
  exit 1
fi
commit="$(git rev-parse HEAD)"
if [ "$commit" != "$(git rev-parse origin/main)" ]; then
  echo "Local main and origin/main differ: push or pull first." >&2
  exit 1
fi

notes="${NOTES:-}"
if [ -z "$notes" ]; then
  previous="$(git describe --tags --abbrev=0 2>/dev/null || true)"
  if [ -z "$previous" ]; then
    echo "No earlier release to list changes from: pass NOTES='...'." >&2
    exit 1
  fi
  notes="$(git log --pretty='- %s' "$previous..HEAD" \
    | grep -vE '^- (docs|chore|ci|test|style|build|refactor)(\(.*\))?!?:' || true)"
  notes="${notes:-Maintenance release.}"
fi

gh release create "$version" --draft --target "$commit" --title "$version" --notes "$notes"
echo "Draft created. Check it on GitHub, then Publish release to build and deploy $version."
