#!/usr/bin/env bash
set -euo pipefail
for d in $(find labs -mindepth 1 -maxdepth 1 -type d | sort); do
  echo "==> $d"
  go run "./$d"
done
