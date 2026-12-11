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

previous="$(git describe --tags --abbrev=0 2>/dev/null || true)"
changes="${NOTES:-}"
if [ -z "$changes" ]; then
  if [ -z "$previous" ]; then
    echo "No earlier release to list changes from: pass NOTES='...'." >&2
    exit 1
  fi
  # Groups user-facing commits by Conventional Commits type and drops internal ones.
  changes="$(git log --reverse --pretty='%s' "$previous..HEAD" | awk '
    function item(text, breaking) {
      text = toupper(substr(text, 1, 1)) substr(text, 2)
      return "- " (breaking ? "**Breaking:** " : "") text "\n"
    }
    {
      if (match($0, /^[a-z]+(\([^)]*\))?!?: /)) {
        prefix = substr($0, 1, RLENGTH); text = substr($0, RLENGTH + 1)
        type = prefix; sub(/[(!:].*/, "", type)
        breaking = index(prefix, "!") > 0
      } else {
        type = ""; text = $0; breaking = 0
      }
      if (type ~ /^(docs|chore|ci|test|style|build|refactor)$/) next
      if (type == "feat") features = features item(text, breaking)
      else if (type == "fix") fixes = fixes item(text, breaking)
      else other = other item(text, breaking)
    }
    END {
      if (features) printf "### Features\n%s\n", features
      if (fixes) printf "### Fixes\n%s\n", fixes
      if (other) printf "### Other\n%s\n", other
    }')"
  changes="${changes:-- Maintenance release.}"
fi

repo="$(gh repo view --json nameWithOwner --jq .nameWithOwner)"
if [ -n "$previous" ]; then
  changelog="https://github.com/$repo/compare/$previous...$version"
else
  changelog="https://github.com/$repo/commits/$version"
fi

notes="## What's changed

$changes

**Docker image:** \`ghcr.io/irvingmg/skilloper:$version\`
**Full changelog:** $changelog"

gh release create "$version" --draft --target "$commit" --title "$version" --notes "$notes"
echo "Draft created. Check it on GitHub, then Publish release to build and deploy $version."
