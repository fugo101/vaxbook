#!/bin/sh
# go-version.sh: prints version=X.Y.Z, the Go version of the golang image in the
# Dockerfile, as a step output for the workflows' setup-go steps. The image
# builds what ships and Dependabot bumps it, so CI tests that same Go. Fails when
# there is no such version or more than one: with an empty version, setup-go would
# use whatever Go the runner has.
set -eu
cd "$(dirname "$0")/.."
# Every golang image outside a comment counts, in whatever form it is written.
version=$(grep -v '^[[:space:]]*#' Dockerfile |
	grep -oE '(^|[[:space:]=/])golang([:@][^[:space:]]+)?([[:space:]]|$)' |
	sed -E 's/^.?golang//; s/[[:space:]]//g; s/@.*//; s/^://; s/^$/untagged/' | sort -u | xargs)
if ! echo "$version" | grep -qxE '[0-9]+\.[0-9]+\.[0-9]+'; then
	echo "Dockerfile: want one exact golang image version (X.Y.Z), got: ${version:-none}" >&2
	exit 1
fi
echo "version=$version"
