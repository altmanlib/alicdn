#!/usr/bin/env bash
# Release: bump VERSION, tag vX.Y.Z, push; the Release workflow builds binaries and creates the GitHub Release.
# Usage:
#   ./scripts/release.sh           # bump patch
#   ./scripts/release.sh 1.2.3     # set explicit version
set -euo pipefail

usage() {
  echo "Usage: $0 [version]" >&2
  echo "Example: $0 1.2.3" >&2
  echo "Without a version, increment the patch number in VERSION." >&2
  exit 2
}

VERSION="${1:-}"
REMOTE="${RELEASE_REMOTE:-origin}"
VERSION_FILE=VERSION

if [ "$#" -gt 1 ] || [ ! -f "$VERSION_FILE" ]; then
  usage
fi

CURRENT_VERSION=$(tr -d '[:space:]' < "$VERSION_FILE")
if ! [[ "$CURRENT_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Invalid version in $VERSION_FILE: $CURRENT_VERSION" >&2
  exit 1
fi

if [ -z "$VERSION" ]; then
  IFS=. read -r major minor patch <<< "$CURRENT_VERSION"
  VERSION="$major.$minor.$((10#$patch + 1))"
  echo "Auto-incremented: $CURRENT_VERSION -> $VERSION"
fi

if ! [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Invalid version: $VERSION" >&2
  exit 2
fi

if [ -n "$(git status --porcelain)" ]; then
  echo "Refusing to release from a dirty working tree" >&2
  exit 1
fi

TAG="v$VERSION"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
  echo "Tag already exists: $TAG" >&2
  exit 1
fi

echo "Running checks"
go test ./...
go vet ./...

if [ "$VERSION" != "$CURRENT_VERSION" ]; then
  printf '%s\n' "$VERSION" > "$VERSION_FILE"
fi

if ! git diff --quiet -- "$VERSION_FILE"; then
  git add "$VERSION_FILE"
  git commit -m "chore: bump version to $VERSION"
fi

echo "Creating tag $TAG"
git tag -a "$TAG" -m "Release $TAG"

echo "Pushing current branch and tag to $REMOTE"
git push "$REMOTE" HEAD
git push "$REMOTE" "$TAG"

echo "Release $TAG complete; wait for the Release workflow to attach binaries"
