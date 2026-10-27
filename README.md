# Elgato HD60 X audio switch and Facecam bulk mode for Linux

Small tools for two Elgato devices, without Elgato Studio or Camera Hub:

- **HD60 X Rev.2 (`0fd9:008a`)**: select **3.5 mm analog audio** or **HDMI audio**. Run it before using the card in OBS.
- **Facecam (`0fd9:0078`)**: switch to bulk streaming so it works through a USB hub.

They do not replace OBS, install a driver, or port Elgato Studio. The HD60 X commands were reverse-engineered from Elgato Studio 1.1.0 and checked on a card under macOS. **The Linux tools are compiled and unit-tested, but not yet tested with a connected card on Linux.**

| Tool | What it does | Platforms |
| --- | --- | --- |
| `hd60x-select` | Interactive: pick a card and an audio input with the arrow keys | Linux (macOS/Windows unverified) |
| `hd60x-audio-go` | Scriptable: `status`, `analog`, or `hdmi` | Linux AMD64/ARM64 |
| `facecam-bulk` | Switch a Facecam to bulk streaming | Linux AMD64/ARM64 |

All tools find their device themselves; no `/dev/hidrawN` lookup is needed.

## Build

Requires Go 1.23+. `hd60x-select` also needs cgo, a C compiler and, on Linux, libudev headers (`sudo apt install build-essential libudev-dev` or `sudo pacman -S --needed base-devel systemd-libs`). The other two need Linux 5.11+ and no third-party libraries.

```sh
make select   # hd60x-select
make go       # hd60x-audio-go and facecam-bulk
make go-test
```

## Interactive: hd60x-select

```sh
./hd60x-select
```

It lists connected HD60 X Rev.2 cards (asks which one if there are several), shows the current input, and lets you pick **Analog audio** or **HDMI audio**. The change is read back from the card before it prints `Verified`.

### Linux installer

```sh
./install.sh   # or: make install
```

Asks for administrator approval once to install `/usr/local/bin/hd60x-select` and the HD60 X-only USB permission rule `/etc/udev/rules.d/70-hd60x-audio.rules`, then reloads udev rules. Unplug and reconnect the card once, then run `hd60x-select` **without sudo**. Running the installer again updates the same files.

## Scriptable: hd60x-audio-go

```sh
sudo ./hd60x-audio-go status
sudo ./hd60x-audio-go analog
sudo ./hd60x-audio-go hdmi
```

Success prints `analog` or `hdmi`. A change is checked with device readback; failures exit nonzero. If the setting already matches, nothing is written. `status` only queries.

It finds the card's control node (USB interface 7) through `/sys/class/hidraw`. With several cards connected it refuses to guess; pass the node first, e.g. `sudo ./hd60x-audio-go /dev/hidraw10 status`. `Permission denied` means your user cannot open the node: use `sudo`, or install the udev rule above.

Before sending anything it verifies the USB vendor/product IDs. It uses the existing Linux `hidraw` driver and does not detach video/audio drivers, change gain, flash firmware, or change EDID. Its lock stops two copies of these tools running together, but cannot stop unrelated software sending commands. See [GO-GUIDE.md](GO-GUIDE.md) for a plain-English walkthrough of the code and command bytes.

## OBS

1. Connect your analog audio cable to the HD60 X's 3.5 mm input.
2. Select analog audio.
3. In OBS, use the HD60 X for video and select its USB audio input in an Audio Input Capture source (ALSA or PulseAudio/PipeWire). Avoid capturing the same audio twice.

This changes what the **card** captures. It does not create a new Linux sound device or change OBS's microphone. Restart the OBS audio source if it was already open. An `analog` result confirms the card's setting, **not** that a signal is present: a PS5 using controller/headphone audio needs a physical cable to the 3.5 mm input.

Persistence across power loss or replugging is unverified. Check `status` after reconnecting and reapply if necessary. Verify the OBS audio meter and a recording.

## Facecam hub stream: facecam-bulk

The original Facecam streams isochronous by default. Through a USB hub that turns on the blue light but delivers no frames. Camera Hub switches it to bulk with one 1024-byte HID output report: report ID 0, then `00 B7 01`. A short write does not switch it.

```sh
sudo ./facecam-bulk
```

The camera disconnects and comes back with a bulk streaming endpoint; reselect the V4L2 source in OBS. With several Facecams, pass one node: `sudo ./facecam-bulk /dev/hidrawN`. It refuses any device that is not a Facecam. Camera Hub's separate startup mode is not set, so a replug can return to isochronous.

## Code layout

- `cmd/hd60x-select`, `cmd/hd60x-audio`, `cmd/facecam-bulk`: the three tools.
- `internal/elgato`: Elgato USB IDs, device discovery (Linux sysfs, macOS `system_profiler`, Windows PnP), and finding, opening, and verifying Linux hidraw nodes.
- `internal/capture`: maps a discovered HD60 X to its HID control interface for `hd60x-select`.
- `internal/audio`: the audio-source query, setter, and readback checks shared by both HD60 X tools.
