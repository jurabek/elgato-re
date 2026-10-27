# HD60 X audio source switch for Linux

A small standalone utility for selecting **3.5 mm analog audio** or **HDMI audio** on an **Elgato HD60 X Rev.2 (`0fd9:008a`)**. Run it before using the card in OBS. It does not replace OBS, install a driver, or port Elgato Studio.

Reverse-engineered from the installed Elgato Studio 1.1.0 device-support library. The analog command was accepted and read back on the connected card under macOS. **The Linux executable has been compiled and unit-tested, but not tested with a USB-connected card on Linux.** See [REVERSE-ENGINEERING.md](REVERSE-ENGINEERING.md).

## Interactive CLI

`hd60x-select` finds connected HD60 X Rev.2 cards (asks which one if there are several), shows the current input, and lets you pick **Analog audio** or **HDMI audio** with the arrow keys. The change is read back from the card before it prints `Verified`. No USB paths needed.

Needs Go 1.23+, cgo, a C compiler and, on Linux, libudev headers (`sudo apt install build-essential libudev-dev` or `sudo pacman -S --needed base-devel systemd-libs`).

```sh
make select
./hd60x-select
```

### Linux installer

```sh
./install.sh   # or: make install
```

Asks for administrator approval once to install `/usr/local/bin/hd60x-select` and the HD60 X-only USB permission rule `/etc/udev/rules.d/70-hd60x-audio.rules`, then reloads udev rules. Unplug/reconnect the card once, then run `hd60x-select` **without sudo**. Running the installer again updates the same files.

macOS/Windows discovery and hardware use are unverified. Gain control is not implemented.

## Readable Go command-line version

The Go implementation lives in [`cmd/hd60x-audio/main_linux.go`](cmd/hd60x-audio/main_linux.go). It uses the same observed USB commands and safety checks as the C version, with no third-party dependencies. See [GO-GUIDE.md](GO-GUIDE.md) for a plain-English walkthrough of the code and command bytes.

Requires Go 1.23+, Linux 5.11+, and an AMD64 or ARM64 machine:

```sh
make go
go test ./cmd/hd60x-audio

sudo ./hd60x-audio-go status
sudo ./hd60x-audio-go analog
sudo ./hd60x-audio-go hdmi
```

The program finds the card's hidraw node (USB interface 7) itself. With several cards connected it refuses to guess; pass the node first, e.g. `sudo ./hd60x-audio-go /dev/hidraw10 status`. `Permission denied` means your user cannot open the device node; use `sudo`. An `analog` result confirms the selected register value, **not** the presence of an audio signal. A PS5 using controller/headphone audio needs a physical audio cable to the HD60 X's 3.5 mm input. OBS must capture the HD60 X USB audio device separately from its video.

## Build the original C version on Linux

Requires Linux 5.11+, a C compiler, Make, and Linux userspace headers. No third-party libraries.

```sh
# Debian / Ubuntu, if build tools are missing:
sudo apt install build-essential linux-libc-dev

make
make test
```

## Find your card

```sh
grep -Hi 'HID_ID=0003:00000FD9:0000008A' /sys/class/hidraw/hidraw*/device/uevent
```

For example, `/sys/class/hidraw/hidraw3/device/uevent` means `/dev/hidraw3`. Numbers can change after reconnecting. If there is no match, check `lsusb`: the original HD60 X (`0fd9:0082`) is deliberately **not supported** by this version.

## Select analog audio

Close any other program controlling the card's settings. Substitute your actual hidraw node:

```sh
sudo ./hd60x-audio /dev/hidraw3 status
sudo ./hd60x-audio /dev/hidraw3 analog

# To switch back:
sudo ./hd60x-audio /dev/hidraw3 hdmi
```

Success prints `analog` or `hdmi`. A change is checked with device readback; failures exit nonzero. If the setting already matches, no source-setting write is sent. `status` sends a query but does not change the audio-source register.

The utility verifies the USB vendor/product IDs before sending commands. It uses the existing Linux `hidraw` driver and does not detach the video/audio drivers, change gain, flash firmware, or change EDID. Its lock prevents two copies of this utility running together, but cannot prevent unrelated software issuing commands.

## OBS

1. Connect your analog audio cable to the HD60 X's 3.5 mm input.
2. Run the `analog` command.
3. In OBS, use the HD60 X for video and select its USB audio input in an Audio Input Capture source (ALSA or PulseAudio/PipeWire, depending on your setup). Avoid capturing the same audio twice.

This changes what the **card** captures. It does not create an additional Linux sound device or select a different microphone in OBS. Start or restart the OBS audio source if it was already open.

Persistence across power loss/replugging is unverified. Check `status` after reconnecting and reapply if necessary. Do not assume USB readback proves an end-to-end audible signal; verify the OBS audio meter and a recording.

## Facecam hub stream

The original Facecam (`0fd9:0078`) streams isochronous by default. Through a USB hub that starts the blue light and delivers no frames. Camera Hub switches it to bulk with one 1024-byte HID output report: report ID 0, then `00 B7 01`. A short write does not switch it. The camera disconnects and enumerates a bulk streaming endpoint. This does not set Camera Hub's separate startup mode, so a replug can come back isochronous.

```sh
make go
sudo ./facecam-bulk
```

It finds the Facecam's hidraw node itself; with several Facecam nodes, pass one: `sudo ./facecam-bulk /dev/hidrawN`.

Reselect the V4L2 source in OBS after it reconnects. The command refuses any device that is not this Facecam.
