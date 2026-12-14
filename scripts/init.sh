#!/usr/bin/env bash
# Turn the template into a project: rename the app and the Go module.
#
#   make init NAME=myapp MODULE=github.com/coltoneshaw/myapp
#
# NAME becomes the binary (cmd/<NAME>, cmd/<NAME>-migrate), the compose
# project, the Postgres user and database, and the UI title. MODULE becomes
# the Go import path everywhere, including the goimports local prefix and the
# tygo package path. Run once, on a fresh copy; it removes itself when done.
set -euo pipefail

name="${1:-}"
module="${2:-}"
old_name="starter"
old_module="github.com/coltoneshaw/starter"

usage() { echo "usage: make init NAME=myapp MODULE=github.com/you/myapp" >&2; exit 2; }
[[ -n "$name" && -n "$module" ]] || usage
[[ "$name" =~ ^[a-z][a-z0-9-]*$ ]] || { echo "NAME must be lowercase letters, digits and dashes, starting with a letter" >&2; exit 2; }
[[ "$module" =~ ^[a-zA-Z0-9._~/-]+$ ]] || { echo "MODULE does not look like a Go module path" >&2; exit 2; }
cd "$(dirname "$0")/.."
[[ -d "cmd/$old_name" ]] || { echo "cmd/$old_name not found: has this template already been initialised?" >&2; exit 1; }

# Every text file we own. Lockfiles and go.sum are generated; node_modules and
# build output are not ours.
files=()
while IFS= read -r -d '' f; do files+=("$f"); done < <(
  find . -type f \
    -not -path './.git/*' -not -path './web/node_modules/*' -not -path './web/.yarn/*' \
    -not -path './.tools/*' -not -path './bin/*' -not -path './tmp/*' \
    -not -path './internal/httpapi/webui/*' -not -path './web/test-results/*' \
    -not -name 'go.sum' -not -name 'yarn.lock' -not -name '*.png' -not -name 'init.sh' \
    -print0
)

# Module path first (it contains the old name), then the bare name as a word.
OLD_MODULE="$old_module" NEW_MODULE="$module" OLD_NAME="$old_name" NEW_NAME="$name" \
  perl -pi -e '
    s/\Q$ENV{OLD_MODULE}\E/$ENV{NEW_MODULE}/g;
    s/\b\Q$ENV{OLD_NAME}\E\b/$ENV{NEW_NAME}/g;
  ' "${files[@]}"

# yarn.lock records the workspace's own package name; without this the next
# `yarn install --immutable` refuses the lockfile.
# Re-resolved rather than edited, because yarn keeps entries sorted by name.
# Versions do not move: every other entry is already locked.
(cd web && corepack yarn install --mode=update-lockfile >/dev/null)

# Plain mv: git notices the rename on the next `git add -A`.
mv "cmd/$old_name-migrate" "cmd/$name-migrate"
mv "cmd/$old_name" "cmd/$name"

# The template-only section of the README and this script are done with.
perl -0pi -e 's/<!-- template:start -->.*?<!-- template:end -->\n?//s' README.md
perl -0pi -e 's/\ninit: ## Rename this template.*?\n\t\@\.\/scripts\/init\.sh.*?\n//s;  s/ init clean(?=\n)/ clean/' Makefile
rm -f scripts/init.sh
rmdir scripts 2>/dev/null || true

go mod tidy >/dev/null
go build ./...
echo "renamed to $name ($module)."
echo "next: make db-up && make ui-install && make check"
