#!/usr/bin/env bash
# Makes a GitHub release of notat: Linux binaries, checksums, a tag and
# the release itself.
#
#   scripts/release.sh v0.1.0 notes.md
#
# notes.md holds the release notes shown on GitHub.
set -euo pipefail

version=${1:-}
notes=${2:-}
if [[ ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: scripts/release.sh vX.Y.Z notes.md" >&2
	exit 1
fi
if [[ -z $notes || ! -f $notes ]]; then
	echo "release notes file not found: '$notes'" >&2
	exit 1
fi

cd "$(dirname "$0")/.."
for f in README.md LICENSE THIRD_PARTY.md; do
	[[ -f $f ]] || { echo "$f is missing" >&2; exit 1; }
done
if [[ -n $(git status --porcelain) ]]; then
	echo "the working tree has uncommitted changes" >&2
	exit 1
fi
if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
	echo "tag $version already exists" >&2
	exit 1
fi
git fetch -q origin
if [[ $(git rev-parse HEAD) != $(git rev-parse '@{u}') ]]; then
	echo "main isn't the same as on GitHub; push or pull first" >&2
	exit 1
fi

echo "Checking…"
go vet ./...
go test ./...

dist=dist/$version
rm -rf "$dist"
mkdir -p "$dist"
for arch in amd64 arm64; do
	name=notat_${version}_linux_${arch}
	echo "Building $name…"
	mkdir -p "$dist/$name"
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
		-ldflags "-s -w -X main.version=$version" -o "$dist/$name/notat" .
	cp README.md LICENSE THIRD_PARTY.md "$dist/$name/"
	mkdir "$dist/$name/licenses"
	cp internal/spell/dict/LICENSE-*.txt "$dist/$name/licenses/"
	tar -C "$dist" -czf "$dist/$name.tar.gz" "$name"
	rm -r "${dist:?}/$name"
done
(cd "$dist" && sha256sum ./*.tar.gz | sed 's| \./| |' >checksums.txt)

echo "Tagging $version and publishing the release…"
git tag -a "$version" -m "notat $version"
git push -q origin "$version"
gh release create "$version" "$dist"/* --verify-tag --title "notat $version" --notes-file "$notes"
echo "Done: $(gh release view "$version" --json url -q .url)"
