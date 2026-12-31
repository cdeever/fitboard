#!/usr/bin/env bash
# Asks for the Garmin key and writes it to this tenant's OpenBao namespace.
# Run by `make garmin-key`, in infra/. The key goes from the prompt to
# Terraform's environment, and to no file.
set -euo pipefail

DEEVNET_API_TOKEN=$(terraform output -raw api_token)
export DEEVNET_API_TOKEN

read -rsp "Paste the Garmin Personal API key (it will not show), then Enter: " key
echo
key="${key//[$' \t\r\n']/}"
[[ -n "$key" ]] || { echo "garmin-key: nothing pasted; nothing changed" >&2; exit 1; }
export TF_VAR_garmin_key="$key"

old=$(<garmin-key.version)
umask 077
plan=$(mktemp "${TMPDIR:-/tmp}/garmin-key.XXXXXX")
applying=
finish() { rm -f "$plan"; [[ -n "$applying" ]] || echo "$old" > garmin-key.version; }
trap finish EXIT
echo $((old + 1)) > garmin-key.version

terraform plan -input=false -no-color -out="$plan" >/dev/null
others=$(terraform show -json "$plan" | jq -r '.resource_changes[]
  | select(.change.actions != ["no-op"])
  | select((.address | IN("deevnet_secret.garmin[0]", "deevnet_secret_reader.backend[0]") | not)
           or (.change.actions | index("delete")))
  | "  \(.change.actions | join("+")) \(.address)"')
if [[ -n "$others" ]]; then
  echo "garmin-key: other changes are waiting; make plan and make apply first:" >&2
  echo "$others" >&2
  exit 1
fi

# From here the version stays raised even on a failure: a key half written
# must not share its version with the next one.
applying=1
terraform apply -input=false -no-color "$plan" | grep -E 'complete|Apply'
echo "garmin-key: version $((old + 1)) written. Commit infra/garmin-key.version."
