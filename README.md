# HD60 X audio source switch for Linux

A small standalone utility for selecting **3.5 mm analog audio** or **HDMI audio** on an **Elgato HD60 X Rev.2 (`0fd9:008a`)**. Run it before using the card in OBS. It does not replace OBS, install a driver, or port Elgato Studio.

Reverse-engineered from the installed Elgato Studio 1.1.0 device-support library. The analog command was accepted and read back on the connected card under macOS. **The Linux executable has been compiled and unit-tested, but not tested with a USB-connected card on Linux.** See [REVERSE-ENGINEERING.md](REVERSE-ENGINEERING.md).

## Simple desktop UI (Fyne)

![Elgato device and audio input selection](docs/ui-preview.png)

One window, no tray. The **Device** dropdown lists connected Elgato USB video devices (not Stream Decks or microphones), automatically preferring the supported HD60 X. Selecting an HD60 X Rev.2 shows **Audio Input → Analog audio / HDMI audio**. Other Elgato cameras remain selectable but do not receive unsupported audio commands. No USB paths or terminal searches are needed.

```sh
make ui
./hd60x-ui
```

### Simple Linux installer

With the binary built, run:

```sh
./install.sh
```

The installer asks for administrator approval once to install the app, launcher entry, icon, and Elgato-specific USB permission rule, then reloads udev rules. Unplug/reconnect the card's USB cable once, then open **Elgato Audio Input** from your app launcher or run `/usr/local/bin/hd60x-ui` **without sudo**. No tray, service, or autostart is added. Running the installer again updates the same files.

Alternatively, `make install` builds and installs in one command. Close the window to quit.

See [UI.md](UI.md) for native build dependencies, macOS/Windows builds, and limitations. Linux discovery was checked against the connected Facecam and HD60 X; macOS/Windows discovery and hardware use are unverified. Gain control is not implemented.

## Readable Go command-line version

The Go implementation lives in [`cmd/hd60x-audio/main_linux.go`](cmd/hd60x-audio/main_linux.go). It uses the same observed USB commands and safety checks as the C version, with no third-party dependencies. See [GO-GUIDE.md](GO-GUIDE.md) for a plain-English walkthrough of the code and command bytes.

Requires Go 1.23+, Linux 5.11+, and an AMD64 or ARM64 machine:

```sh
make go
go test ./cmd/hd60x-audio

# Find the device node (the number can change after reconnecting):
grep -Hi 'HID_ID=0003:00000FD9:0000008A' /sys/class/hidraw/hidraw*/device/uevent

# Example only: use the node found above.
sudo ./hd60x-audio-go /dev/hidraw10 status
sudo ./hd60x-audio-go /dev/hidraw10 analog
sudo ./hd60x-audio-go /dev/hidraw10 hdmi
```

The device must be supplied explicitly; the program does not scan USB devices. `Permission denied` means your user cannot open the device node; use `sudo`. An `analog` result confirms the selected register value, **not** the presence of an audio signal. A PS5 using controller/headphone audio needs a physical audio cable to the HD60 X's 3.5 mm input. OBS must capture the HD60 X USB audio device separately from its video.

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
grep -Hi 'HID_ID=0003:00000FD9:00000078' /sys/class/hidraw/hidraw*/device/uevent
sudo ./facecam-bulk /dev/hidrawN
```

Reselect the V4L2 source in OBS after it reconnects. The command refuses any device that is not this Facecam.
