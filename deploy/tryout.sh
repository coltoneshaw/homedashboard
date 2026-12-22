#!/bin/sh
# A long-lived try-out of a commit, built from source with deploy/compose.yml.
#
#   deploy/tryout.sh PROJECT ENV_FILE SRC_DIR [REF]
#
# Or give the first three as TRYOUT_PROJECT, TRYOUT_ENV_FILE and TRYOUT_SRC
# in the environment (arguments win). Nothing here names a host, a path or a
# project: they are all yours.
#
#   PROJECT   the compose project name: lower-case letters, digits, hyphens.
#             Never homedashboard, homedashboard-deploy or homedashboard-smoke-*. Not the dev, deploy or smoke project.
#   ENV_FILE  compose's variables and the app's secrets in one file
#             (POSTGRES_PASSWORD, PUBLIC_URL, COOKIE_SECURE,
#             INTEGRATIONS_SEAL_KEY, ...), mode 600. README "Deploying".
#   SRC_DIR   where the commit is unpacked. An existing one is moved aside to
#             SRC_DIR.<timestamp>, never deleted.
#   REF       the commit to build. Default: main, in the checkout this script
#             is in (TRYOUT_REPO to use another).
#
# Set TRYOUT_STAGING=yes to add deploy/compose.staging.yml (the stand-ins for
# YNAB and Google, no accounts). The database volume belongs to the project
# and is kept between runs, so a new commit upgrades the same data.
#
# It archives the commit, builds, runs `up -d --wait` and prints the commit
# and the version. A try-out is not a release: only a published release is
# deployed (docs/ship.md).
set -eu

usage() {
	echo "usage: $0 PROJECT ENV_FILE SRC_DIR [REF]" >&2
	exit 2
}

project=${1:-${TRYOUT_PROJECT:-}}
envfile=${2:-${TRYOUT_ENV_FILE:-}}
src=${3:-${TRYOUT_SRC:-}}
ref=${4:-${TRYOUT_REF:-main}}
[ -n "$project" ] && [ -n "$envfile" ] && [ -n "$src" ] || usage

case $project in
*[!a-z0-9-]* | -*)
	echo "tryout: project must be lower-case letters, digits and hyphens: '$project'" >&2
	exit 2
	;;
homedashboard | homedashboard-deploy | homedashboard-smoke-*)
	echo "tryout: '$project' is the dev, deploy or smoke project; give a try-out its own name" >&2
	exit 2
	;;
esac
[ -f "$envfile" ] || {
	echo "tryout: no env file at '$envfile'" >&2
	exit 2
}

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
repo=${TRYOUT_REPO:-$here/..}
repo=$(CDPATH='' cd -- "$repo" && pwd)
while :; do
	case $src in
	?*/) src=${src%/} ;;
	*) break ;;
	esac
done
case $src in
/*) ;;
*) src=$(pwd)/$src ;;
esac
case $src in
/ | "$(pwd)" | "$(pwd)"/. | */. | */.. | */./* | */../*)
	echo "tryout: refusing SRC_DIR '$src'" >&2
	exit 2
	;;
esac
case $repo/ in
"$src"/*)
	echo "tryout: SRC_DIR '$src' would hold the checkout it is built from" >&2
	exit 2
	;;
esac
envfile=$(CDPATH='' cd -- "$(dirname -- "$envfile")" && pwd)/$(basename -- "$envfile")

commit=$(git -C "$repo" rev-parse --verify --quiet "$ref^{commit}") || {
	echo "tryout: '$ref' is not a commit in $repo" >&2
	exit 1
}
version=$(git -C "$repo" describe --tags --always --abbrev=12 "$commit")

if [ -e "$src" ]; then
	aside=$src.$(date -u +%Y%m%dT%H%M%SZ)
	[ ! -e "$aside" ] || {
		echo "tryout: '$aside' exists already" >&2
		exit 1
	}
	mv -- "$src" "$aside"
	echo "tryout: moved the old source to $aside"
fi
mkdir -p -- "$src"
git -C "$repo" archive --format=tar "$commit" | tar -x -C "$src"
[ -f "$src/deploy/compose.yml" ] || {
	echo "tryout: the unpacked commit has no deploy/compose.yml in '$src'" >&2
	exit 1
}

# The app's secrets come from the same file; the path is absolute because
# compose reads APP_ENV_FILE relative to deploy/ in the new source.
APP_ENV_FILE=${APP_ENV_FILE:-$envfile}
VERSION=$version
# An image of this try-out's own, so two try-outs (and the published image)
# never share a tag. Set here: the shell wins over --env-file.
tag=$(printf '%s' "$version" | tr -c 'A-Za-z0-9_.-' '-')
IMAGE=homedashboard-tryout-$project:$tag
MOCK_IMAGE=homedashboard-tryout-$project-mock:$tag
export APP_ENV_FILE VERSION IMAGE MOCK_IMAGE
set -- -p "$project" --env-file "$envfile" -f "$src/deploy/compose.yml"
[ "${TRYOUT_STAGING:-}" = yes ] && set -- "$@" -f "$src/deploy/compose.staging.yml"

docker compose "$@" up -d --build --wait --wait-timeout 300

echo "tryout: project $project is up"
echo "commit:  $commit"
echo "version: $version"
