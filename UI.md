# Elgato audio input UI

One Go binary, one [Fyne](https://github.com/fyne-io/fyne) window. No tray, service, or autostart.

## Build and run

```sh
make ui
./hd60x-ui
```

Equivalent build: `go build -o hd60x-ui ./cmd/hd60x-ui`.

Needs Go 1.23+, cgo, a C compiler, and the platform's GUI development headers. On Linux, also needs libudev headers:

```sh
# Arch / Omarchy, if prerequisites are missing:
sudo pacman -S --needed base-devel libglvnd libx11 libxcursor libxrandr libxinerama libxi libxxf86vm systemd-libs

# Debian / Ubuntu alternative:
# sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libudev-dev
```

### Simple Linux installer

After building, run this once from the project directory:

```sh
./install.sh
```

Or use `make install` to build and install together. The installer asks for administrator approval once, installs the following files, and reloads udev rules:

| File | Purpose |
| --- | --- |
| `/usr/local/bin/hd60x-ui` | App executable |
| `/usr/local/share/applications/hd60x-ui.desktop` | App launcher entry |
| `/usr/local/share/icons/hicolor/scalable/apps/hd60x-audio.svg` | App icon |
| `/etc/udev/rules.d/70-hd60x-audio.rules` | USB permission rule for `0fd9:008a` only |

Unplug and reconnect the card's **USB cable**, then open **Elgato Audio Input** from the launcher or run `/usr/local/bin/hd60x-ui` as your normal user. No terminal device searches or manual rule copying are needed. Re-running the installer updates those same four files; it does not install build dependencies, add autostart, launch the GUI, or send device commands. The installer is Linux-only.

**Do not run the GUI with sudo.** Root cannot access your desktop session, which causes the GLFW / XDG_RUNTIME_DIR authorization failure. The app rejects root launches before initializing Fyne. Do not use `xhost +` or copy desktop credentials to root.

The permission rule grants access to the active local desktop user through systemd-logind/udev `uaccess`, not world-writable USB permissions. Device discovery works independently of permission to open the HID control interface.

## Use

1. The **Device** dropdown lists connected USB video devices whose name contains **Elgato**.
2. The supported HD60 X Rev.2 is automatically selected when present. Otherwise the first available Elgato camera is selected.
3. Selecting an **HD60 X Rev.2 (`0fd9:008a`)** shows **Audio Input → Analog audio / HDMI audio**. The current source is read first; changing it is checked with readback.
4. Selecting Facecam or another unsupported model hides input controls and explains the limitation. No audio-source commands are sent to it.
5. **Refresh** rescans devices and reads the selected input without changing it. It preserves the user's device choice while that device remains connected.
6. Closing the window exits. Nothing remains in the tray.

Physical cameras are listed once, even when Linux exposes both video and metadata nodes. Identical model names receive numbered labels. Internal USB IDs stay hidden; the app maps the selected camera to its own HID control interface, rather than controlling the first HD60 X it finds.

Controls are disabled while scanning or communicating. A failed read clears the input selection; the app never guesses a source. More than one identical card can be selected when physical identity can be matched safely. If it cannot distinguish cards, it refuses the command.

## Other platforms

Build on the target OS: a plain `GOOS=...` cross-build is not sufficient for the cgo/OpenGL GUI.

- **macOS:** install Go and Xcode Command Line Tools (`xcode-select --install`), then `go build -o hd60x-ui ./cmd/hd60x-ui`.
- **Windows:** install Go and a compatible 64-bit MinGW-w64 GCC on PATH, then `go build -ldflags="-H=windowsgui" -o hd60x-ui.exe ./cmd/hd60x-ui`.

Discovery uses Linux video sysfs entries, macOS `system_profiler` camera/USB data, or Windows' built-in PowerShell PnP camera listing. No ffmpeg installation is needed. Native HIDAPI handles the control messages; no Zadig driver replacement is required or recommended. On macOS, the HID interface is opened non-exclusively.

Linux camera-to-HID matching uses the physical USB parent. macOS/Windows use serial identity; without a serial, matching is allowed only for a single camera of that model and a unique supported control interface. Ambiguity is an error, never a reason to pick an arbitrary card.

**Only Linux was built and exercised locally.** macOS/Windows parsers have fixture tests and native CI builds are defined in `.github/workflows/build-ui.yml`, but their real device discovery, control transfers, and audible capture remain unverified. OS discovery calls have a 30-second timeout and run off the UI thread.

## Tests and code

```sh
go test -race ./...
go vet ./...
make test
make test-install          # Sandboxed installer test; no root or system changes

# Optional Linux hardware discovery check: no device commands are sent.
HD60X_ENUMERATE=1 go test ./internal/capture -run TestConnectedVideoDiscovery -count=1 -v

# Save a fake-device UI screenshot without touching hardware.
HD60X_PREVIEW=/tmp/hd60x-preview.png go test ./internal/ui -run TestPanelPreview -count=1
```

- `internal/audio/`: source-query/set/readback protocol, shared with the original Go CLI.
- `internal/capture/`: video device discovery, camera-to-HID matching, and USB operations.
- `internal/ui/`: device dropdown, conditional audio selector, and screenshot-matched dark theme.
- `cmd/hd60x-ui/`: startup and Linux root-session guard.

The app sends no firmware, EDID, or gain commands. Linux shares the CLI's cooperative device lock; on macOS/Windows, run only one controller instance and close other settings utilities. A verified `analog` setting does not prove an audio signal: the PS5/controller still needs a physical cable to the card's 3.5 mm input, and OBS must capture the HD60 X USB audio device separately from video.
