#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 0 || $(uname -s) != Linux ]]; then
  echo "This installer is for Linux. Run: ./install.sh" >&2
  exit 1
fi

source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
if [[ ! -x "$source_dir/hd60x-select" ]]; then
  echo "Build the app first with 'make select', then run ./install.sh again." >&2
  exit 1
fi
for file in packaging/70-hd60x-audio.rules; do
  if [[ ! -r "$source_dir/$file" ]]; then
    echo "Missing installer file: $source_dir/$file" >&2
    exit 1
  fi
done
for tool in install udevadm; do
  if ! command -v "$tool" >/dev/null; then
    echo "Required tool not found: $tool" >&2
    exit 1
  fi
done

as_root=()
if (( EUID != 0 )); then
  if ! command -v sudo >/dev/null; then
    echo "sudo is required to install the app and USB permission rule." >&2
    exit 1
  fi
  echo "Administrator approval is needed to install the app and its USB permission rule."
  as_root=(sudo)
fi

# One elevation installs files and reloads rules.
"${as_root[@]}" bash -euo pipefail -c '
  source_dir=$1
  install -Dm755 "$source_dir/hd60x-select" /usr/local/bin/hd60x-select
  install -Dm644 "$source_dir/packaging/70-hd60x-audio.rules" /etc/udev/rules.d/70-hd60x-audio.rules
  udevadm control --reload-rules
' install-hd60x "$source_dir"

printf '\nInstallation complete.\n'
echo "Unplug and reconnect the HD60 X USB cable once to apply USB access."
echo "Then run, as your normal user without sudo:"
echo "  hd60x-select"
