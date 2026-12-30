#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
./challenge generate 1000
[[ $(wc -l < data/1000.txt) -eq 1000 ]]
[[ -s data/1000.out ]]
awk -F';' 'NF != 2 || $2 !~ /^-?[0-9][0-9]?\.[0-9]$/ { exit 1 }' data/1000.txt
go run tools/generate.go 1000 data/repeat.out >data/repeat.txt
cmp data/repeat.txt data/1000.txt
cmp data/repeat.out data/1000.out
go run tools/generate.go 3 data/check.out >data/check.txt
[[ $(< data/check.out) == '{Canberra=11.1/11.1/11.1, Miami=7.7/7.7/7.7, Yakutsk=7.2/7.2/7.2}' ]]
if ./challenge generate 0; then exit 1; fi
python3 compare/test_compare.py
