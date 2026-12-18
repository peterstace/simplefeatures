#!/usr/bin/env bash
#
# Populates tools/.cache with JTS sources at the ported commit, the JUnit jars
# needed to type-check the JTS tests, and compiled JTS core classes for the
# oracle.

set -euo pipefail

# The ported commit, from the master branch of
# https://github.com/locationtech/jts.
JTS_COMMIT=2bedbab61d007fbeb0d61696fdc8cf50bf05edeb
JUNIT_VERSION=4.13.1
JUNIT_SHA1=cdd00374f1fee76b11e2a9d127405aa3f6be5b6a
HAMCREST_VERSION=1.3
HAMCREST_SHA1=42a25dc3219429f0e5d060061f71acb49bf010a0

tools_dir="$(cd "$(dirname "$0")" && pwd)"
cache="$tools_dir/.cache"
mkdir -p "$cache"

fetch_jar() {
	local url="$1" sha1="$2" dest="$3"
	if [[ ! -f "$dest" ]]; then
		curl -fsSL -o "$dest.tmp" "$url"
		echo "$sha1  $dest.tmp" | sha1sum -c --quiet
		mv "$dest.tmp" "$dest"
	fi
}

# Everything built from JTS is discarded when the cache holds another commit.
src="$cache/jts"
classes="$cache/jts-classes"
if [[ "$(cat "$cache/jts-commit" 2>/dev/null)" != "$JTS_COMMIT" ]]; then
	rm -rf "$src" "$classes" "$cache/oracle-classes" "$cache/jts-commit"
	tmp="$(mktemp -d)"
	curl -fsSL "https://github.com/locationtech/jts/archive/$JTS_COMMIT.tar.gz" |
		tar -xz -C "$tmp"
	mv "$tmp/jts-$JTS_COMMIT" "$src"
	rmdir "$tmp"
	echo "$JTS_COMMIT" >"$cache/jts-commit"
fi

fetch_jar "https://repo1.maven.org/maven2/junit/junit/$JUNIT_VERSION/junit-$JUNIT_VERSION.jar" \
	"$JUNIT_SHA1" "$cache/junit.jar"
fetch_jar "https://repo1.maven.org/maven2/org/hamcrest/hamcrest-core/$HAMCREST_VERSION/hamcrest-core-$HAMCREST_VERSION.jar" \
	"$HAMCREST_SHA1" "$cache/hamcrest-core.jar"

if [[ ! -d "$classes" ]]; then
	find "$src/modules/core/src/main/java" -name '*.java' >"$cache/jts-sources.txt"
	javac --release 8 -nowarn -encoding UTF-8 -d "$classes.tmp" @"$cache/jts-sources.txt" 2>&1 |
		grep -v -e '^Note:' -e 'bootstrap classpath' -e '^warning: \[options\]' -e '^[0-9]* warning' || true
	mv "$classes.tmp" "$classes"
fi
