#!/usr/bin/env bash
# Keeps a copy of an athlete's race results from Athlinks, as its API answers:
#
#   tools/athlinks/copy.sh ATHLETE_ID
#
# The number is the one in the address of the athlete's page. The key is asked
# for and not kept; one comes from https://athlinks.3scale.net/signup. Each
# copy is a new file under data/athlinks/, which is never committed.
set -euo pipefail

id=${1:-}
[[ $id =~ ^[0-9]+$ ]] || { echo "usage: $0 ATHLETE_ID" >&2; exit 2; }
api=${ATHLINKS_API:-https://api.athlinks.com}
out=$(cd "$(dirname "$0")/../.." && pwd)/data/athlinks
read -rsp "Athlinks API key: " key; echo >&2
[[ $key =~ ^[A-Za-z0-9_-]+$ ]] || { echo "that does not look like a key" >&2; exit 2; }

umask 077
mkdir -p "$out"
new=$(mktemp "$out/.new.XXXXXX")
trap 'rm -f "$new"' EXIT
# The address has the key in it, so it is given on stdin: other programs can
# read a command line.
curl -sS --fail --max-time 60 -o "$new" -K - <<<"url = \"$api/athletes/results/$id?format=json&key=$key\""

# A refusal is a 200 too, and says why in Description.
python3 - "$new" <<'P'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except ValueError:
    sys.exit("Athlinks did not answer with JSON; nothing was kept")
if isinstance(d, dict) and "DebugInformation" in d and set(d) <= {"Status", "Description", "DebugInformation"}:
    sys.exit("Athlinks refused, and nothing was kept: " + str(d.get("Description")).split(":")[0])
def longest(x):
    here = [len(x)] if isinstance(x, list) else []
    for v in (x.values() if isinstance(x, dict) else x if isinstance(x, list) else []):
        here += longest(v)
    return here
print("the longest list in it has", max(longest(d), default=0), "entries")
P
kept=$out/results-$(date +%Y-%m-%d-%H%M%S).json
mv "$new" "$kept"
echo "kept $kept"
