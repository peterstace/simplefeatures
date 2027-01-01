#!/usr/bin/env bash
#
# Records the JDK's results in internal/jts/javaruntime/testdata, and generates
# the runtime's Unicode and locale tables. Run it with "make jtsgenerate".

set -euo pipefail

tools_dir="$(cd "$(dirname "$0")" && pwd)"
runtime_dir="$(dirname "$tools_dir")/javaruntime"
cd "$tools_dir/jdkvectors"

# The output is moved into the runtime once every program has succeeded.
out="$tools_dir/.cache/jdkvectors"
mkdir -p "$out/testdata"

java CollVectors.java "$out/testdata"
java IoVectors.java "$out/testdata"
java TextVectors.java "$out/testdata"
java MathVectors.java >"$out/testdata/math.txt"
java -XX:+UnlockExperimentalVMOptions -XX:hashCode=3 \
	--add-opens java.base/java.util=ALL-UNNAMED \
	HashVectors.java >"$out/testdata/hash.txt"
java --add-exports java.base/jdk.internal.icu.lang=ALL-UNNAMED \
	TextCharDataGen.java >"$out/text_chardata.go"
java TextLocaleDataGen.java >"$out/text_localedata.go"
gofmt -w "$out/text_chardata.go" "$out/text_localedata.go"

mv "$out"/testdata/*.txt "$runtime_dir/testdata/"
mv "$out/text_chardata.go" "$out/text_localedata.go" "$runtime_dir/"
