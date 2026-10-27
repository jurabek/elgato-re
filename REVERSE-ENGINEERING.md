# Investigation: HD60 X HDMI / analog audio selection

## Scope and result

Only the Audio Input dropdown in the supplied screenshots, for the connected HD60 X. No reconstruction of the recording UI, video processing, gain, firmware updater, or OBS plugin.

The installed app is `/Applications/Elgato Studio.app`, not `~/Applications/Elgato Studio`. Its Info.plist reports version **1.1.0**, build **1170**. It is a native macOS application; its shipped executable is not Linux source that can simply be recompiled. The deliverable is a separate implementation of the observed device command.

## Target identity

- Device observed through macOS IORegistry: vendor `0x0fd9`, product `0x008a`, USB HID interface **7**.
- The packaged `ElgatoDeviceCapabilities.json` names product 138 (`0x008a`) **Game Capture HD60 X Rev.2**. The original revision has product `0x0082` and is outside this implementation's scope.
- Library inspected: `Contents/Frameworks/EGAVDeviceSupport.framework/Versions/A/EGAVDeviceSupport`.
- Original universal library SHA-256: `b1d2565c67d93d790be577749750e21462998094d88872a76bbbfe84cb4aed07`.
- REA 6.7.0 / Hopper inspected its ARM64 slice. This was static analysis, not execution of the vendor code. Native sessions were owned by CLI processes and closed on command completion. No MCP/client configuration was changed.

## Static trace

Canonical REA Evidence JSON is retained in `evidence/`. Pseudocode is recovered representation, not original source. In particular, Hopper omits some register assignments in pseudocode; instruction evidence resolves the source-to-byte mapping.

| Observation | Evidence |
| --- | --- |
| Exported `SetAudioInputSelection` dispatches to the device implementation. | `set-audio-api.json`: `ev_2766530249319ed7c84e2db666433cb038637f14e6da885ce39ee392765f0cdc` |
| `CCamLinkSupport::SetAudioInputSelection` writes one byte to I2C address `0x55`, register `0x08`. The ARM64 `cmp x21,#2; cset w8,eq` produces 1 for the second input and 0 otherwise. | `set-audio-device.json`: `ev_815b7e902ca17a2f1093bc0be536ea35ee686baad40d63d49c5ad164f1175efb`; `set-audio-instructions.json` |
| `GetAudioInputSelection` reads the same address/register. | `get-audio-device.json`: `ev_c308fa27b1c1e973295601bc0c0cf7b21449b197997070a6593f052afb07995c` |
| The PD575-family write branch builds `[length+5, 6, address, length+1, register, data...]`, then sends output report 6. The read branch sends `[6, 7, address, 1, register, length]`, then requests input report 5 with length `0x7ff`. | `write-i2c.json`, `read-i2c.json`; read Evidence `ev_68aad20fe6b37d464553440d5c734adadbed05e63aa6ca29394e70bb81febbb3` |
| HID transport prepends the nonzero report ID for output and calls `IOHIDDeviceSetReport`. Input uses `IOHIDDeviceGetReport`. The I2C reader skips the first returned byte. | `write-hid.json`, `read-hid.json`, `read-hid-instructions.json` |
| Initialization selects the PD575-family flag and recognizes Rev.2 product IDs `0x8a/0x8b`. | `init-device.json` |

### Resulting USB commands

All numbers below are hex. Use HID **output**, not feature reports, on interface 7.

```text
Select analog: 06 06 06 55 02 08 01
Select HDMI:   06 06 06 55 02 08 00
Query source:  06 06 07 55 01 08 01
```

The first `06` is the HID report ID. For readback, request HID **input report 5**, with a **2,047-byte buffer**. Observed analog response: `00 01` (two bytes, without an echoed report ID). The implementation accepts only two-byte responses whose first byte is zero and second byte is 0 or 1. It treats anything else as failure rather than guessing.

The zero first byte is treated conservatively as a success/header byte; its full semantics are not established. The supplied screenshot shows analog selected, and the native readback corroborates the mapping `01 = analog`. `00 = HDMI` follows the two-input setter mapping; a physical HDMI-to-analog transition was not separately tested.

## Native hardware probe (observed)

A separately compiled temporary C probe used CoreFoundation/IOKit directly, matched only `0fd9:008a`, sent the query above, and called `IOHIDDeviceGetReport`. It did not launch or patch the vendor app. Elgato Studio remained running, so concurrent vendor polling is a limitation of this probe.

With a 255-byte GET_REPORT buffer, the device returned `0xe0005000` (USB pipe stalled). With the vendor code's `0x7ff` request size:

```text
get_result=0x0 length=2 first_bytes=00 01
```

Sending the analog output report and reading back:

```text
analog_set_result=0x0
get_result=0x0 length=2 first_bytes=00 01
```

The card was already set to analog. This confirms acceptance of that write and an analog readback, not a measured state transition, persistence, or audible recording. No firmware, EDID, or gain commands were sent.

## Linux implementation and checks

`hd60x-audio.c` uses only Linux hidraw, `write`, and `HIDIOCGINPUT`. It validates `HIDIOCGRAWINFO` before any device command, accepts only USB `0fd9:008a`, rejects malformed readback, checks short writes, and verifies requested changes. It does not detach kernel drivers. A cooperative file lock prevents concurrent copies of this utility.

Linux transport semantics were checked against these upstream kernel sources (ordinary source inspection, not REA Evidence):

- https://github.com/torvalds/linux/blob/master/include/uapi/linux/hidraw.h
- https://github.com/torvalds/linux/blob/master/drivers/hid/hidraw.c
- https://github.com/torvalds/linux/blob/master/drivers/hid/usbhid/hid-core.c

`HIDIOCGINPUT` performs a control GET_REPORT. For a nonzero report number, the USB response replaces the buffer directly; the utility must not assume an additional report-ID byte precedes `00 01`. With this device's input-only interrupt endpoint, hidraw output writes fall back to a control SET_REPORT.

Built as a Linux AArch64 ELF and tested in an existing Debian-based Linux container, with networking disabled. Both optimized tests and AddressSanitizer/UndefinedBehaviorSanitizer tests passed. A `/dev/null` smoke test was rejected by the identity ioctl without sending commands. Build artifacts were cleaned; compile on your Linux machine for its architecture. Mock-transport tests cover exact query and setter bytes, both source directions, already-selected behavior, wrong identity, short transfers, malformed responses, I/O errors, lock failure, permission denial, and disagreeing readback. These tests do not access hardware.

## Readable Go implementation

`cmd/hd60x-audio/main_linux.go` implements the same reports and identity/readback checks using Go's standard library. The only unsafe boundary is the Linux `ioctl` call. Its ioctl constants use the Linux AMD64/ARM64 ABI; builds are restricted to those architectures. The existing C implementation and commands remain unchanged. [GO-GUIDE.md](GO-GUIDE.md) explains the protocol and code in plain English.

Go tests use a fake HID device to check the exact query/setter bytes, both source directions, idempotent selection, identity rejection, locking, transport failures, malformed responses, and failed readback. `/dev/null` is rejected by the real identity ioctl. These checks do not prove hardware audio capture.

## Interactive CLI

`cmd/hd60x-select` is an interactive terminal prompt ([promptui](https://github.com/manifoldco/promptui)) that finds connected HD60 X Rev.2 cards and switches the audio input. `internal/elgato` enumerates Elgato USB video devices through Linux sysfs, macOS system_profiler, or Windows PnP, and opens and verifies Linux hidraw nodes for the CLIs. `internal/capture` maps the selected camera to its own HID control interface; only USB `0fd9:008a`, interface 7, is permitted for source commands. Linux uses the physical USB parent to associate interfaces. Other platforms use serial identity or a unique-model fallback and reject ambiguity.

The native backend uses `github.com/sstallion/go-hid` and shares `internal/audio` with `cmd/hd60x-audio` for the exact query, setter, and conservative readback checks. Linux also shares the cooperative hidraw lock. macOS opens non-exclusively. Windows can normalize a three-byte reply only when it explicitly starts with report ID 5; all other unexpected framing fails validation.

A narrowly matched `uaccess` udev rule is supplied in `packaging/` so the CLI runs as the local desktop user without sudo. Device discovery was checked locally on Linux with the earlier GUI; the CLI itself has not been run against hardware. macOS/Windows discovery and native hardware behavior remain unverified. No gain commands were added.

## Remaining checks

- **Unresolved:** physical USB use from Linux, including kernel/firmware-specific behavior.
- **Unresolved:** HDMI-to-analog physical transition, persistence across replug/power cycle, and OBS audible capture.
- **Intentionally excluded:** other product IDs/revisions, gain adjustment, firmware changes, a GUI, and automatic device permissions.

Next hardware check: build on Linux, identify the card's hidraw node, run `status`, then `analog`, and verify an OBS meter/recording with an analog signal connected. If there is an error, keep its exact text and the output of `lsusb` and `uname -r`; do not try arbitrary HID commands.
