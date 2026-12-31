#!/usr/bin/env python3
"""
Writes what the tenant issued for a display into the display's `creds`
partition: the WiFi key, its broker account, and the CA the broker's
certificate is verified against.

Every value comes from the tenant's Terraform outputs (infra/), so nothing is
typed, pasted or left in shell history. Only that partition is written, so a
display can be provisioned again without being rebuilt.

After the cover screen's tool in github.com/cdeever/eds (ADR-0004).
"""
import argparse
import csv
import json
import os
import re
import subprocess
import sys
import tempfile

PROJECT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
INFRA = os.path.join(os.path.dirname(os.path.dirname(PROJECT)), 'infra')

# Must match main/config/credentials.h. A mismatch does not fail loudly: the
# firmware finds nothing and starts with no keys.
PARTITION, NAMESPACE = 'creds', 'display'

# What the firmware's buffers hold (credentials.c), terminator excluded; NVS
# holds a string of at most 4000 bytes with its own.
LIMITS = {'wifi_ssid': 32, 'wifi_pass': 63, 'mqtt_uri': 159, 'mqtt_user': 64, 'mqtt_pass': 64, 'mqtt_ca': 3999}


def fail(why):
    sys.exit(f'provision: {why}')


def terraform_outputs():
    env = dict(os.environ)
    try:
        with open(os.path.join(INFRA, '.backend.env')) as f:
            env.update(line.strip().split('=', 1) for line in f if '=' in line and not line.startswith('#'))
    except FileNotFoundError:
        fail('infra/.backend.env is missing: it reaches the Terraform state')
    result = subprocess.run(['terraform', 'output', '-json'], cwd=INFRA, env=env, capture_output=True, text=True)
    if result.returncode != 0:
        fail(f'terraform output failed:\n{result.stderr.strip()}')
    return {name: output['value'] for name, output in json.loads(result.stdout).items()}


def compiled(name, default):
    """A setting this checkout builds with: sdkconfig's, else the Kconfig default."""
    try:
        with open(os.path.join(PROJECT, 'sdkconfig')) as f:
            match = re.search(rf'^CONFIG_{name}="(.*)"$', f.read(), re.M)
            return match.group(1) if match else default
    except FileNotFoundError:
        return default


def settings():
    device = compiled('FB_DISPLAY_ID', 'display-1')
    log_topic = f"{compiled('FB_TOPIC_PREFIX', 'fitboard')}/log/{device}"
    outputs = terraform_outputs()
    for name in ('flash', 'broker'):
        if name not in outputs:
            fail(f'the tenant has no output {name!r}: has it been applied?')
    wifi, accounts = outputs['flash']['wifi'], outputs['flash']['mqtt']
    if device not in accounts:
        fail(f"no device {device!r} in the tenant; it has: {', '.join(sorted(accounts))}")
    account = accounts[device]
    # The broker does not report a mismatch: what was not granted is dropped.
    if log_topic not in account['publish']:
        fail(f"the firmware logs to {log_topic}, and its account may only publish to {account['publish']}")
    try:
        with open(os.path.join(INFRA, 'deevnet-root-ca.pem')) as f:
            ca = f.read()
    except FileNotFoundError:
        fail('infra/deevnet-root-ca.pem is missing')
    if 'BEGIN CERTIFICATE' not in ca:
        fail('infra/deevnet-root-ca.pem is not a PEM certificate')
    values = {
        'wifi_ssid': wifi['ssid'],
        'wifi_pass': wifi['psk'],
        'mqtt_uri': f"mqtts://{outputs['broker']['address']}",
        'mqtt_user': account['user'],
        'mqtt_pass': account['pass'],
        'mqtt_ca': ca,
    }
    for name, limit in LIMITS.items():
        size = len(values[name].encode())
        if not 0 < size <= limit:
            fail(f'{name} is {size} bytes; the firmware takes 1 to {limit}')
    return device, values


def creds_partition():
    with open(os.path.join(PROJECT, 'partitions.csv')) as f:
        for line in f:
            fields = [field.strip() for field in line.split('#')[0].split(',')]
            if fields[0] == PARTITION:
                return fields[3], fields[4]
    fail(f'partitions.csv has no {PARTITION}')


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('-p', '--port', help='serial port the display is on')
    parser.add_argument('--dry-run', action='store_true', help='build the image and stop')
    args = parser.parse_args()
    if not args.port and not args.dry_run:
        fail('no serial port: PORT=')
    idf = os.environ.get('IDF_PATH') or fail('IDF_PATH is not set: activate ESP-IDF first')

    device, values = settings()
    offset, size = creds_partition()
    print(f'{device}, from the tenant (secrets not shown):')
    for name in ('wifi_ssid', 'mqtt_uri', 'mqtt_user'):
        print(f'  {name:10} {values[name]}')

    # These files hold the secrets: private, outside the repository, and gone
    # as soon as the display has them.
    with tempfile.TemporaryDirectory() as tmp:
        table, image = os.path.join(tmp, 'creds.csv'), os.path.join(tmp, 'creds.bin')
        with open(table, 'w', newline='') as f:
            rows = csv.writer(f)
            rows.writerow(('key', 'type', 'encoding', 'value'))
            rows.writerow((NAMESPACE, 'namespace', '', ''))
            for name, value in values.items():
                if name == 'mqtt_ca':
                    path = os.path.join(tmp, 'ca.pem')
                    with open(path, 'w') as ca:
                        ca.write(value)
                    rows.writerow((name, 'file', 'string', path))
                else:
                    rows.writerow((name, 'data', 'string', value))
        generator = os.path.join(idf, 'components', 'nvs_flash', 'nvs_partition_generator', 'nvs_partition_gen.py')
        made = subprocess.run([sys.executable, generator, 'generate', table, image, size],
                              capture_output=True, text=True)
        if made.returncode != 0:
            fail('the partition could not be made; its output is not shown, as it may hold the secrets')
        if args.dry_run:
            print(f'dry run: {os.path.getsize(image)} bytes made for {offset}; no display was touched')
            return
        written = subprocess.run([sys.executable, '-m', 'esptool', '-p', args.port, 'write-flash', offset, image],
                                 capture_output=True, text=True)
        if written.returncode != 0:
            fail(f'flashing failed:\n{written.stderr.strip() or written.stdout.strip()}')
    print(f'written to {offset}; the display restarts with them')


if __name__ == '__main__':
    main()
