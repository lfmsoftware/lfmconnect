#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Works out the next version and checks that main is ready for it. It is used by
# the workflow "Create new LFMconnect version", and changes nothing itself.
#
# Usage: new-version.sh fix|feature|major
# It needs git with all tags, gh, GH_TOKEN and GITHUB_REPOSITORY.
set -eu

fail() {
  echo "::error::$1"
  echo "**Stopped:** $1" >>"$summary"
  exit 1
}

step=$1
summary=${GITHUB_STEP_SUMMARY:-/dev/stdout}
output=${GITHUB_OUTPUT:-/dev/null}
commit=$(git rev-parse HEAD)

last=$(git tag --list | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
[ -n "$last" ] || fail "There is no earlier version to count from."
IFS=. read -r major minor patch <<EOF
${last#v}
EOF
case $step in
  fix) next=v$major.$minor.$((patch + 1)) ;;
  feature) next=v$major.$((minor + 1)).0 ;;
  major) next=v$((major + 1)).0.0 ;;
  *) fail "Unknown step: $step" ;;
esac

git merge-base --is-ancestor "$last" "$commit" ||
  fail "main does not contain $last."
# A merge commit has the pull request's number in the first line and its title in
# the next one.
changes=$(git log --first-parent --format='- %s%n%b' "$last..$commit" | awk '
  /^- Merge pull request #/ { number = $5; next }
  number != "" && NF { print "- " number " " $0; number = "" }
  /^- / { print }')
[ -n "$changes" ] || fail "main has nothing new since $last."
waiting=$(gh api "repos/$GITHUB_REPOSITORY/pulls?state=open&base=main&per_page=100" --jq '.[] | "- #\(.number) \(.title)"')

# Titles are free text, so they go only to the summary page. GitHub reads
# commands from the log.
{
  echo "## $next"
  echo
  echo "### New since $last"
  echo
  echo "$changes"
  echo
  echo "### Not included: pull requests that are still open"
  echo
  echo "${waiting:-None}"
  echo
} >>"$summary"
echo "The next version is $next. The summary of this run lists what it contains."

# The checks of this exact commit must pass. Wait for them if they still run.
tries=0
while :; do
  result=$(gh api "repos/$GITHUB_REPOSITORY/actions/workflows/ci.yml/runs?head_sha=$commit&event=push&per_page=1" \
    --jq '.workflow_runs[0] | if . == null then "missing" elif .status == "completed" then .conclusion else "running" end')
  case $result in
    success) break ;;
    running | missing) ;;
    *) fail "The checks of main ended with \"$result\". Look at them on the Actions page first." ;;
  esac
  tries=$((tries + 1))
  [ $tries -le "${MAX_TRIES:-60}" ] || fail "The checks of main are not ready ($result). Try again later."
  echo "Waiting for the checks of main ($result)"
  sleep "${WAIT:-30}"
done

echo "The checks of main have passed." >>"$summary"
echo "version=$next" >>"$output"
