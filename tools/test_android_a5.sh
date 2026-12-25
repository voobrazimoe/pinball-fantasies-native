#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
javac -d "$scratch" trilogy/hosts/android/java/io/github/voobrazimoe/trilogy/AudioPolicy.java hosts/android/tests/AudioPolicyTest.java
java -cp "$scratch" io.github.voobrazimoe.trilogy.AudioPolicyTest
# A3 now also exercises actual native focus/route coordination and stale tokens.
sh tools/test_android_a3.sh
sh tools/test_android_a4.sh
