#!/usr/bin/env bash
# Releases one module from the checked-out commit of main. The notes are the PR
# titles, grouped like those of photosync: GoReleaser cannot release tags with a
# prefix without Pro.
#
# Input:  MODULE, the directory of the module; BUMP, "next" (default) or
#         "major"; PUBLISH, "1" runs the two release commands, unset or any
#         other value prints them instead.
# Exit:   0 released, previewed or nothing to release; 1 on any error.
set -euo pipefail

module="${MODULE:?MODULE must name the directory of a module}"
bump="${BUMP:-next}"

if ! [[ -f ".svu.$module.yml" ]]; then
  echo "error: '$module' is not a module of this repository" >&2
  exit 1
fi
case "$bump" in
  next | major) ;;
  *)
    echo "error: BUMP must be next or major, not '$bump'" >&2
    exit 1
    ;;
esac

# The tag cannot be taken back, so nothing runs it unless PUBLISH is exactly 1.
run() {
  if [[ "${PUBLISH-}" == 1 ]]; then
    "$@"
  else
    echo "$@"
  fi
}

titles() {
  git log --reverse --format='- %s' "$range" -- "$module/" | grep "$@" || true
}

section() {
  local items
  items="$(titles "${@:2}")"
  if [[ -n "$items" ]]; then
    printf '## %s\n\n%s\n\n' "$1" "$items"
  fi
}

last="$(git describe --tags --abbrev=0 --match "$module/v*" 2>/dev/null || true)"
# A rerun of an old run after a newer release would number the version on an
# old commit; a shallow clone would name the first release again.
latest="$(git for-each-ref --count=1 --sort=-v:refname --format='%(refname:short)' "refs/tags/$module/v*")"
if [[ "$last" != "$latest" ]]; then
  echo "error: HEAD does not contain the latest tag $latest; update from main" >&2
  exit 1
fi
range="${last:+$last..}HEAD"
# A major release is asked for by hand: it may come with no new commits.
if [[ "$bump" != major && -z "$(titles .)" ]]; then
  echo "No changes in $module/ since ${last:-the beginning}: nothing to release"
  exit 0
fi
# svu needs a previous tag, so the first release of a module is named here.
if [[ -n "$last" ]]; then
  tag="$(make -s --no-print-directory next-version MODULE="$module" BUMP="$bump")"
else
  tag="$module/v0.1.0"
fi
# v2 and later need a /vN module path, which a manual run cannot add.
if [[ "$bump" == major && "$tag" != "$module/v1.0.0" ]]; then
  echo "error: a manual major release is only $module/v1.0.0, not '$tag'" >&2
  exit 1
fi
# The tag rulesets forbid deleting or moving a tag: a wrong name would stay.
if ! [[ "$tag" =~ ^"$module"/v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "error: '$tag' is not a version of $module" >&2
  exit 1
fi

notes="$(mktemp)"
trap 'rm -f "$notes"' EXIT
breaking='^- [a-z]+\([^)]*\)!:'
{
  section "Breaking changes" -E "$breaking"
  section "Features" -E '^- feat\([^)]*\):'
  section "Bug fixes" -E '^- fix\([^)]*\):'
  section "Documentation" -E '^- docs\([^)]*\):'
  section "Other" -vE "$breaking"'|^- (feat|fix|docs)\([^)]*\):'
} >"$notes"

echo "Release $tag"
cat "$notes"
run gh release create "$tag" --target "$(git rev-parse HEAD)" --title "$tag" --notes-file "$notes"
run env GOPROXY=https://proxy.golang.org go list -m "github.com/Windemiatrix/go-libs/$module@${tag#"$module"/}"
