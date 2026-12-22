#!/usr/bin/env bash
# Fetches the spellchecker's dictionaries and their licences into
# internal/spell/dict/, where they are built into notat. Run it only to
# update them: change the versions below first.
set -euo pipefail

libreoffice=79195b017e6d70151337856c59e7d13d311d6630 # commit in LibreOffice/dictionaries
scowl=2026.02.25                                     # release of en-wl/wordlist

cd "$(dirname "$0")/.."
out=internal/spell/dict
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$out"

get() { curl -sSfL --max-time 60 -o "$tmp/$1" "$2"; }

# Danish, by Stavekontrolden.
da=https://raw.githubusercontent.com/LibreOffice/dictionaries/$libreoffice/da_DK
get da_DK.aff "$da/da_DK.aff"
get da_DK.dic "$da/da_DK.dic"
get README_da_DK.txt "$da/README_da_DK.txt"
get MPL-1.1.txt https://raw.githubusercontent.com/spdx/license-list-data/v3.25.0/text/MPL-1.1.txt
{
	cat "$tmp/README_da_DK.txt"
	printf '\n\n==== Mozilla Public License 1.1, the licence notat uses it under ====\n\n'
	cat "$tmp/MPL-1.1.txt"
} >"$out/LICENSE-da_DK.txt"

# US and British English, from SCOWL.
for lang in en_US en_GB-ise; do
	get "$lang.zip" "https://github.com/en-wl/wordlist/releases/download/rel-$scowl/hunspell-$lang-$scowl.zip"
	unzip -q -o "$tmp/$lang.zip" -d "$tmp/$lang"
	cp "$tmp/$lang/$lang.aff" "$tmp/$lang/$lang.dic" "$tmp/"
done
cp "$tmp/en_US/README_en_US.txt" "$out/LICENSE-en.txt"

for lang in da_DK en_US en_GB-ise; do
	for ext in aff dic; do
		gzip -9n <"$tmp/$lang.$ext" >"$out/$lang.$ext.gz"
	done
done
ls -l "$out"
