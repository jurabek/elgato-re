# HD60 X audio source switch for Linux

A small standalone utility for selecting **3.5 mm analog audio** or **HDMI audio** on an **Elgato HD60 X Rev.2 (`0fd9:008a`)**. Run it before using the card in OBS. It does not replace OBS, install a driver, or port Elgato Studio.

Reverse-engineered from the installed Elgato Studio 1.1.0 device-support library. The analog command was accepted and read back on the connected card under macOS. **The Linux executable has been compiled and unit-tested, but not tested with a USB-connected card on Linux.** See [REVERSE-ENGINEERING.md](REVERSE-ENGINEERING.md).

## Build on Linux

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
