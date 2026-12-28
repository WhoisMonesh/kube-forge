#!/usr/bin/env bash
set -euo pipefail
python3 -c 't=open("{{.cfgPath}}").read(); assert t.index("aescbc") < t.index("identity"), "aescbc must precede identity"'
