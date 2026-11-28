#!/usr/bin/env bash
# next-version.sh BUMP PRERELEASE
#
# Prints the next release as KEY=VALUE lines (version, tag, previous, bump), for
# $GITHUB_OUTPUT. Reads only git tags and commit messages, so it runs the same
# on a laptop as in the release workflow.
#
#   BUMP        auto | patch | minor | major
#   PRERELEASE  true | false   (true appends -rc.N)
#
# auto reads the commits since the last stable tag, Conventional Commits style:
# a `!` after the type or a BREAKING CHANGE footer is major, feat is minor,
# anything else is patch. Below 1.0.0 a breaking change bumps minor, the 0.x
# convention; leaving 0.x is a deliberate `major`.
#
# Versions come from stable tags (vX.Y.Z) only, so a final release after a run
# of release candidates lands on the version they were heading for, and an rc
# series already ahead of the bump wins: v0.2.0-rc.3 plus `patch` off v0.1.4 is
# v0.2.0-rc.4, never 0.1.5-rc.1, which would sort below what it supersedes.
set -euo pipefail

bump="${1:-auto}"
prerelease="${2:-false}"

stable="$(git tag -l 'v*' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n1 || true)"
range="${stable:+$stable..}HEAD"

if [[ -n "$stable" && "$(git rev-list --count "$range")" == 0 ]]; then
  echo "nothing to release: HEAD is $stable" >&2
  exit 1
fi

if [[ "$bump" == auto ]]; then
  subjects="$(git log --format=%s "$range")"
  bodies="$(git log --format=%b "$range")"
  if grep -qE '^[a-z]+(\([^)]*\))?!:' <<<"$subjects" || grep -qE '^BREAKING[ -]CHANGE:' <<<"$bodies"; then
    bump=major
  elif grep -qE '^feat(\([^)]*\))?:' <<<"$subjects"; then
    bump=minor
  else
    bump=patch
  fi
  [[ "$bump" == major && "${stable:-v0}" == v0* ]] && bump=minor
fi

IFS=. read -r major minor patch <<<"${stable#v}"
major="${major:-0}" minor="${minor:-0}" patch="${patch:-0}"
case "$bump" in
  major) next="$((major + 1)).0.0" ;;
  minor) next="$major.$((minor + 1)).0" ;;
  patch) next="$major.$minor.$((patch + 1))" ;;
  *) echo "unknown bump: $bump (auto, patch, minor or major)" >&2; exit 1 ;;
esac

inflight="$(git tag -l 'v*-rc.*' | sed -nE 's/^v([0-9]+\.[0-9]+\.[0-9]+)-rc\.[0-9]+$/\1/p' | sort -V | tail -n1 || true)"
if [[ -n "$inflight" ]]; then
  next="$(printf '%s\n%s\n' "$next" "$inflight" | sort -V | tail -n1)"
fi

if [[ "$prerelease" == true ]]; then
  # The highest rc number, not a count: a deleted rc must not have its number reused.
  last="$(git tag -l "v$next-rc.*" | sed -nE "s/^v${next//./\\.}-rc\.([0-9]+)$/\1/p" | sort -n | tail -n1 || true)"
  version="$next-rc.$(( ${last:-0} + 1 ))"
  # Notes for an rc cover what changed since the nearest release in its history, rc or
  # not. Not a version sort: sort -V ranks v0.2.0-rc.3 above v0.2.0.
  previous="$(git describe --tags --abbrev=0 --match 'v[0-9]*' HEAD 2>/dev/null || true)"
else
  version="$next"
  previous="$stable"
fi

if git rev-parse -q --verify "refs/tags/v$version" >/dev/null; then
  echo "tag v$version already exists" >&2
  exit 1
fi

echo "version=$version"
echo "tag=v$version"
echo "previous=$previous"
echo "bump=$bump"
