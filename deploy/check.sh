#!/bin/sh
# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Checks the installers. It needs shellcheck, cloud-init, nft and python3.
set -eu
cd "$(dirname "$0")"
shellcheck -e SC1091 check.sh new-version.sh node/build-deb.sh node/test-usb.sh node/image/*.sh node/image/files/*/usr/lib/lfmconnect/* node/package/take-enrolment ../android/*.sh

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
shellcheck licences.sh control/server/install control/server/lfm-update
python3 -I control/test-token-check.py
python3 -I control/test-backup.py
python3 -I control/test-update.py
cloud-init schema --config-file control/cloud-init.yaml

# GitHub shows a workflow that it cannot read only as a failed run without jobs.
if grep -rnE '^(<{7}|>{7}|\|{7}) ' .. --exclude-dir=.git --exclude-dir=node_modules --exclude-dir=dist -I; then
	echo "a merge conflict was left in the files above" >&2
	exit 1
fi
python3 - <<'EOF'
import glob, yaml
for f in glob.glob("../.github/**/*.yml", recursive=True):
    yaml.safe_load(open(f))
EOF

# The compose file inside cloud-init.yaml must be the same as compose.yaml.
python3 - "$work" <<'EOF'
import sys, yaml, pathlib
if len(open("control/cloud-init.yaml", "rb").read()) > 15800:
    sys.exit("cloud-init.yaml is too long: some providers accept 16 KB, and the owner's values need room")
files = {f["path"]: f["content"] for f in yaml.safe_load(open("control/cloud-init.yaml"))["write_files"]}
if files["/etc/lfmconnect/compose.yaml"] != open("control/compose.yaml").read():
    sys.exit("compose.yaml and cloud-init.yaml differ")
for path, content in files.items():
    copy = pathlib.Path("control/server", pathlib.Path(path).name)
    if copy.exists() and content != copy.read_text():
        sys.exit(f"{copy} and cloud-init.yaml differ")
out = pathlib.Path(sys.argv[1])
(out / "admin.nft").write_text(files["/etc/lfmconnect/admin-addresses.nft"])
(out / "control.nft").write_text(files["/etc/nftables.conf"].replace("/etc/lfmconnect/admin-addresses.nft", str(out / "admin.nft")))
EOF
nft -c -f "$work/control.nft"
nft -c -f node/package/nftables.conf
echo "The installers look right."
