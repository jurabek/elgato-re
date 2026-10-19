#!/usr/bin/env bash
set -euo pipefail

project=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
sandbox=$(mktemp -d)
trap 'rm -rf -- "$sandbox"' EXIT
export REAL_INSTALL
REAL_INSTALL=$(command -v install)
export INSTALL_ROOT="$sandbox/installed" INSTALL_LOG="$sandbox/commands.log"
source_dir="$sandbox/source with spaces"
mkdir -p "$source_dir/packaging" "$source_dir/internal/ui" "$sandbox/bin"
cp "$project/install.sh" "$source_dir/"
cp "$project/packaging/hd60x-ui.desktop" "$project/packaging/70-hd60x-audio.rules" "$source_dir/packaging/"
cp "$project/internal/ui/icon.svg" "$source_dir/internal/ui/"
printf '#!/bin/sh\nexit 99\n' > "$source_dir/hd60x-ui"
chmod +x "$source_dir/hd60x-ui"

# Privileged operations are replaced with a sandboxed copy; no system files are changed.
cat > "$sandbox/bin/install" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 && ( $1 == -Dm755 || $1 == -Dm644 ) ]]
case "$3" in
  /usr/local/bin/hd60x-ui|/usr/local/share/applications/hd60x-ui.desktop|/usr/local/share/icons/hicolor/scalable/apps/hd60x-audio.svg|/etc/udev/rules.d/70-hd60x-audio.rules) ;;
  *) echo "Unexpected installation destination: $3" >&2; exit 1 ;;
esac
printf 'install %s\n' "$3" >> "$INSTALL_LOG"
"$REAL_INSTALL" "$1" "$2" "$INSTALL_ROOT$3"
MOCK
cat > "$sandbox/bin/sudo" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
echo authorize >> "$INSTALL_LOG"
[[ ${DENY_AUTH:-0} == 0 ]]
"$@"
MOCK
cat > "$sandbox/bin/udevadm" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$*" == 'control --reload-rules' ]]
echo reload-rules >> "$INSTALL_LOG"
[[ ${FAIL_RELOAD:-0} == 0 ]]
MOCK
cat > "$sandbox/bin/uname" <<'MOCK'
#!/usr/bin/env bash
printf '%s\n' "${TEST_PLATFORM:-Linux}"
MOCK
chmod +x "$sandbox/bin/"*
export PATH="$sandbox/bin:$PATH"

# Running from a different working directory must still find the packaged assets.
(cd "$sandbox"; bash "$source_dir/install.sh") > "$sandbox/output"
cmp "$source_dir/hd60x-ui" "$INSTALL_ROOT/usr/local/bin/hd60x-ui"
cmp "$source_dir/packaging/70-hd60x-audio.rules" "$INSTALL_ROOT/etc/udev/rules.d/70-hd60x-audio.rules"
[[ $(stat -c %a "$INSTALL_ROOT/usr/local/bin/hd60x-ui") == 755 ]]
for file in usr/local/share/applications/hd60x-ui.desktop usr/local/share/icons/hicolor/scalable/apps/hd60x-audio.svg etc/udev/rules.d/70-hd60x-audio.rules; do
  [[ $(stat -c %a "$INSTALL_ROOT/$file") == 644 ]]
done
grep -qx 'Exec=/usr/local/bin/hd60x-ui' "$INSTALL_ROOT/usr/local/share/applications/hd60x-ui.desktop"
[[ $(grep -c '^install ' "$INSTALL_LOG") == 4 ]]
[[ $(grep -c '^reload-rules$' "$INSTALL_LOG") == 1 ]]
if (( EUID != 0 )); then
  [[ $(grep -c '^authorize$' "$INSTALL_LOG") == 1 ]]
fi
grep -q 'Installation complete' "$sandbox/output"
grep -q 'Unplug and reconnect' "$sandbox/output"

# Repeat installation safely, then verify failures never claim success.
bash "$source_dir/install.sh" > "$sandbox/output"
: > "$INSTALL_LOG"
mv "$source_dir/hd60x-ui" "$source_dir/binary-backup"
if bash "$source_dir/install.sh" > "$sandbox/output" 2>&1; then
  echo 'Installer accepted a missing binary' >&2; exit 1
fi
grep -q 'make ui' "$sandbox/output"
[[ ! -s "$INSTALL_LOG" ]]
mv "$source_dir/binary-backup" "$source_dir/hd60x-ui"
if TEST_PLATFORM=Darwin bash "$source_dir/install.sh" > "$sandbox/output" 2>&1; then
  echo 'Installer accepted a non-Linux platform' >&2; exit 1
fi
[[ ! -s "$INSTALL_LOG" ]]
if (( EUID != 0 )); then
  if DENY_AUTH=1 bash "$source_dir/install.sh" > "$sandbox/output" 2>&1; then
    echo 'Installer ignored denied administrator approval' >&2; exit 1
  fi
  ! grep -q '^install ' "$INSTALL_LOG"
fi
if FAIL_RELOAD=1 bash "$source_dir/install.sh" > "$sandbox/output" 2>&1; then
  echo 'Installer ignored a failed rule reload' >&2; exit 1
fi
! grep -q 'Installation complete' "$sandbox/output"

echo 'Installer tests passed (sandboxed commands; no system changes).'
