#!/usr/bin/env bash
# Run the exercise test suite against the reference solutions.
#
# Test files live only under exercises/. This script copies the repository to a
# temporary directory, overwrites every exercise implementation file with its
# counterpart from solutions/, and runs the tests there. A green run proves that
# every task is solvable and every test is correct.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

tar -C "$repo_root" \
	--exclude='./.git' \
	--exclude='./.github' \
	--exclude='./.verify-work' \
	--exclude='./.goprep-data' \
	--exclude='./.vscode' \
	--exclude='./.idea' \
	--exclude='./.cursorignore' \
	--exclude='./.tmp-verify' \
	-cf - . | tar -C "$work" -xf -

missing=0
for topic_dir in "$work"/solutions/*/; do
	topic="$(basename "$topic_dir")"
	target="$work/exercises/$topic"
	if [ ! -d "$target" ]; then
		echo "verify: solutions/$topic has no matching exercises/$topic" >&2
		missing=1
		continue
	fi
	for src in "$topic_dir"*.go; do
		[ -e "$src" ] || continue
		file="$(basename "$src")"
		if [ ! -e "$target/$file" ]; then
			echo "verify: solutions/$topic/$file has no matching exercise file" >&2
			missing=1
			continue
		fi
		cp "$src" "$target/$file"
	done
done

if [ "$missing" -ne 0 ]; then
	echo "verify: solution/exercise trees are out of sync" >&2
	exit 1
fi

# VERIFY_FLAGS lets you pass extra flags, e.g. VERIFY_FLAGS="-count=5" to hunt
# for flaky concurrency tests.
echo "verify: running exercise tests against solutions/ (with -race) ${VERIFY_FLAGS:-}"
cd "$work"
# shellcheck disable=SC2086
go test -race -timeout 600s ${VERIFY_FLAGS:-} ./exercises/...
