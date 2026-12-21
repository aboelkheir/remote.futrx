#!/usr/bin/env bash
# Fresh Ubuntu host only. Use a SHA from a reviewed push to odoo-remote.
set -euo pipefail
[[ $EUID == 0 && $# == 2 && $2 =~ ^[0-9a-f]{40}$ ]] || {
  echo "Usage: sudo bash install-odoo.sh HOSTNAME COMMIT_SHA" >&2
  exit 2
}
target=/opt/remote.futrx
for path in "$target" /opt/remote.futrx.dev /etc/caddy/Caddyfile /etc/remote.futrx; do
  if [[ -e $path || -L $path ]]; then
    echo "Refusing to replace existing installation at $path" >&2
    exit 1
  fi
done
unset FUTRX_INSTALL_DIR FUTRX_LEGACY_INSTALL_DIR GITHUB_TOKEN
if ! command -v git >/dev/null; then
  apt-get update -qq
  apt-get install -y git ca-certificates
fi
git clone --branch odoo-remote --single-branch https://github.com/aboelkheir/remote.futrx.git "$target"
cd "$target"
git merge-base --is-ancestor "$2" origin/odoo-remote
git checkout --detach "$2"
FUTRX_INSTALL_CHECKOUT_SELECTED=1 exec bash infra/install.sh "$1" --ref="$2"
