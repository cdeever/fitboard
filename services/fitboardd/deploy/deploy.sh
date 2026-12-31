#!/usr/bin/env bash
# Puts fitboardd and its OpenBao Agent on the backend workload, under systemd.
# Run by `make deploy`.   deploy.sh user@host path/to/linux/fitboardd
set -euo pipefail
host=$1 bin=$2
here=$(cd "$(dirname "$0")" && pwd)
infra=$here/../../../infra

reader=$(make -s --no-print-directory -C "$infra" garmin-reader)
broker=$(make -s --no-print-directory -C "$infra" broker)
field() { jq -er ".[0].$1" <<<"$reader"; }

stage=$(mktemp -d)
tmp=
trap 'rm -rf "$stage"; [[ -z "$tmp" ]] || ssh "$host" rm -rf "$tmp"' EXIT
cp "$bin" "$here"/*.service "$here"/*.path "$infra/deevnet-root-ca.pem" "$stage/"
if [[ $(jq length <<<"$reader") -gt 0 ]]; then
  sed -e "s|@ADDR@|$(field addr)|" -e "s|@NAMESPACE@|$(field namespace)|" "$here/agent.hcl" > "$stage/agent.hcl"
fi
jq -er '"FB_MQTT_ADDRESS=\(.address)\nFB_MQTT_USERNAME=\(.username)\nFB_MQTT_TOPIC=\(.topic)"' <<<"$broker" > "$stage/broker.env"
tmp=$(ssh "$host" mktemp -d)
scp -q "$stage"/* "$host:$tmp/"
# Secrets go over stdin: into no command line, and no file but their own.
put() { tr -d '\n' | ssh "$host" "sudo sh -c 'umask 077; mkdir -p /etc/fitboardd; cat > /etc/fitboardd/$1'"; }
jq -er .password <<<"$broker" | put mqtt-password
if [[ -f "$stage/agent.hcl" ]]; then
  for id in role_id secret_id; do
    field "$id" | put "$id"
  done
fi

ssh "$host" sudo bash -s "$tmp" <<'REMOTE'
set -euo pipefail
cd "$1"
command -v bao >/dev/null || dnf -qy install openbao
id -u fitboardd-secrets >/dev/null 2>&1 || useradd -r -M -d / -s /usr/sbin/nologin fitboardd-secrets
install -d -m 0755 /etc/fitboardd
install -m 0644 deevnet-root-ca.pem broker.env /etc/fitboardd/
install -m 0755 fitboardd /usr/local/bin/fitboardd
install -m 0644 ./*.service ./*.path /etc/systemd/system/
systemctl daemon-reload
restorecon -R /usr/local/bin/fitboardd /etc/fitboardd /etc/systemd/system
systemctl enable -q fitboardd-key.path fitboardd-secrets
if [[ ! -f agent.hcl ]]; then
  systemctl start fitboardd-key.path
  echo "deploy: installed, not started: there is no Garmin key yet. Next: make key"
  exit 0
fi
install -m 0644 agent.hcl /etc/fitboardd/
# fitboardd is restarted below, once; the watch is off so as not to do it too.
systemctl stop fitboardd-key.path
trap 'systemctl start fitboardd-key.path' EXIT
systemctl restart fitboardd-secrets
for _ in $(seq 20); do [[ -s /run/fitboardd-secrets/garmin-key ]] && break; sleep 1; done
[[ -s /run/fitboardd-secrets/garmin-key ]] || {
  echo "deploy: OpenBao Agent has not fetched the key:" >&2
  journalctl -u fitboardd-secrets -n 20 --no-pager -o cat >&2; exit 1; }
systemctl restart fitboardd
sleep 3
systemctl is-active --quiet fitboardd || { journalctl -u fitboardd -n 20 --no-pager >&2; exit 1; }
echo "deploy: fitboardd is running; make status shows the numbers"
REMOTE
