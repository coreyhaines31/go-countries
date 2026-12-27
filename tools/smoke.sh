#!/bin/sh
# CLI smoke test: builds the countries binary and checks the commands from the
# README. Usage: sh tools/smoke.sh [path/to/countries]
# Without an argument it builds ./cmd/countries into a temporary directory.
set -eu

if [ $# -gt 0 ]; then
    bin=$1
else
    dir=$(mktemp -d)
    trap 'rm -rf "$dir"' EXIT
    bin=$dir/countries
    go build -o "$bin" ./cmd/countries
fi

fail() {
    echo "smoke: $*" >&2
    exit 1
}

# status CODE CMD...: the command exits with CODE.
status() {
    want=$1
    shift
    set +e
    "$@" >/dev/null 2>&1
    got=$?
    set -e
    [ "$got" -eq "$want" ] || fail "$* exited $got, want $want"
}

test "$("$bin" resolve 'United States' | cut -f1)" = US || fail "resolve 'United States'"
test "$("$bin" resolve 'United States')" = "$(printf 'US\tUSA\t840\tUnited States')" || fail "resolve text"
test "$("$bin" resolve USA --json)" = '{"alpha2":"US","alpha3":"USA","numeric":"840","name":"United States"}' || fail "resolve --json"
"$bin" info DE | grep -q Germany || fail "info DE"
test "$("$bin" subdivisions US | wc -l)" -eq 51 || fail "subdivisions US"
test "$("$bin" subdivisions CA | wc -l)" -eq 13 || fail "subdivisions CA"
"$bin" subdivision US-CA | grep -q California || fail "subdivision US-CA"
"$bin" subdivision Canada Quebec | grep -q 'CA-QC' || fail "subdivision Canada Quebec"
test "$("$bin" list | wc -l)" -eq 249 || fail "list"
"$bin" list --json | grep -q '^\[{"alpha2":"AD"' || fail "list --json"
"$bin" --help | grep -q Usage || fail "--help"
test "$("$bin" resolve Atlantis --json)" = '{"error":"unknown_country","input":"Atlantis"}' || fail "resolve Atlantis --json"
test "$("$bin" resolve Atlantis 2>&1)" = 'countries: unknown country: "Atlantis"' || fail "resolve Atlantis message"

status 0 "$bin" resolve USA
status 1 "$bin" resolve Atlantis
status 1 "$bin" subdivision US-ZZ
status 1 "$bin" subdivision EE Tartu
status 2 "$bin" frobnicate
status 2 "$bin"
status 2 "$bin" resolve
status 2 "$bin" --nope

echo "smoke: ok"
