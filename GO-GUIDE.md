# How the Go version talks to your HD60 X

## What this program does

Think of the capture card as having a small switch inside:

- **0 = HDMI audio**: capture sound arriving through HDMI.
- **1 = analog audio**: capture sound arriving through the 3.5 mm socket.

Elgato Studio changes this switch by sending USB messages. This program sends the same observed messages without needing Elgato Studio.

It is a port of the small reverse-engineered audio controller, **not a recreation of the whole Elgato Studio app**. It does not record audio or video, configure the PS5, or change OBS settings.

## Build and use

On Linux AMD64 or ARM64, with Go 1.23 or newer:

```sh
go build -o hd60x-audio-go ./cmd/hd60x-audio
go test ./cmd/hd60x-audio
```

Run it; the program finds the card's USB control device itself:

```sh
sudo ./hd60x-audio-go status
sudo ./hd60x-audio-go analog
sudo ./hd60x-audio-go hdmi
```

The program prints `analog` or `hdmi` after checking the card's response. Errors print to standard error and exit with a nonzero status. `status` sends a query but does not change the switch.

It reads `/sys/class/hidraw` to find the `/dev/hidrawN` node on the card's interface 7: Linux's control connection to this card, not its audio stream. The number can change when USB devices reconnect, which is why it is looked up on every run. With several cards connected, pass the node first: `sudo ./hd60x-audio-go /dev/hidraw10 status`. If opening it says `Permission denied`, your user lacks access: run with `sudo`. No permission changes or driver installation are performed.

## Read the code in this order

Command-line startup is in [`cmd/hd60x-audio/main_linux.go`](cmd/hd60x-audio/main_linux.go). Finding, opening, and verifying the device is in [`internal/elgato/hidraw_linux.go`](internal/elgato/hidraw_linux.go), shared with `facecam-bulk` and `hd60x-select`. The source-selection protocol is in [`internal/audio`](internal/audio), shared with `hd60x-select`. Everything is pure Go; no native libraries are needed.

1. **`main`** passes your command-line arguments to `run` and displays errors.
2. **`run`** checks your arguments. Without a device path, **`elgato.FindHIDRaw`** looks up the card's node in `/sys/class/hidraw`. **`audio.ControlPath`** opens it with **`elgato.OpenHIDRaw`**, refusing symbolic links to avoid opening a different target, and closes it when finished.
3. **`audio.ControlHIDRaw`** calls **`elgato.Claim`**, which asks Linux which device was opened. Only USB vendor `elgato.ElgatoVendorId`, product `elgato.CaptureCard` (HD60 X Rev.2) is accepted, and no commands are sent to other models. `Claim` then takes a lock, and `ControlHIDRaw` delegates to **`audio.Control`** in the shared protocol file. That reads the current setting, changes it only if necessary, and reads it again to confirm. The Linux lock prevents cooperating controllers from running together; it cannot stop unrelated software from sending commands.
4. **`readAudioSource`** sends a query and checks the reply. Unexpected replies are errors, not guesses.
5. **`sendReport`** writes one complete USB message. A partial write counts as a failure.
6. **`elgato.RawFile.Ioctl`** is the low-level bridge to Linux: it asks the kernel to read device identity or fetch a USB input report. The `unsafe` pointer is needed only at this operating-system boundary.

The small `elgato.HIDRaw` interface lets tests substitute a fake card. It is not a plugin framework: it exposes only writing, `Ioctl`, and locking.

## What are these bytes?

A **byte** is a number from 0 to 255. `0x55` is hexadecimal notation for the number 85. Hexadecimal is common when describing USB messages.

The card contains an I2C-accessible setting at address `0x55`, register `0x08`. Think of the address as a building and the register as a particular mailbox. We send a USB command asking the card to read or write that mailbox; we do not directly connect Linux to an I2C bus.

### Select analog audio

```go
report := []byte{6, 6, 6, 0x55, 2, 8, 1}
```

| Position | Value | Meaning in the observed protocol |
| --- | --- | --- |
| 1 | `6` | HID output report ID: which kind of USB message this is |
| 2 | `6` | Length of the following protocol payload including this length byte |
| 3 | `6` | I2C write command |
| 4 | `0x55` | I2C device address |
| 5 | `2` | Register byte plus one data byte |
| 6 | `8` | Audio-source register (`0x08`) |
| 7 | `1` | Analog; use `0` for HDMI |

Only the last byte changes between selecting HDMI and analog.

### Ask which input is selected

```go
query := []byte{6, 6, 7, 0x55, 1, 8, 1}
```

This uses the same report and address, but command `7` means read. The `1` before the register indicates one register-address byte; the final `1` requests one data byte.

After sending this query, we request **input report 5**, using a **2,047-byte buffer**. That size is deliberate: smaller requests stalled the observed card even though the reply itself was only two bytes.

Accepted replies:

```text
00 00 → HDMI
00 01 → analog
```

The first byte must be zero and the second must be zero or one. We treat the first byte as a success/header byte conservatively; its full meaning is not established. Any other length or value is rejected.

The report ID `5` is placed in the request buffer. The observed reply replaces that buffer; it does not include an extra leading `5`.

## Why does Go use those ioctl numbers?

`ioctl` means a device-specific request to the Linux kernel. The constants are Linux HID requests, **not reverse-engineered Elgato commands**:

- `0x80084803`: `HIDIOCGRAWINFO`, read the 8-byte device identity.
- `0xc7ff480a`: `HIDIOCGINPUT(2047)`, request an input report with a 2,047-byte buffer.

The numbers encode the direction, buffer size, device class, and operation. The program restricts builds to Linux AMD64/ARM64, where these encodings match. Linux 5.11 or newer is needed for `HIDIOCGINPUT`. The encoding itself does not change between kernel releases; do not recompute it after a kernel update.

### `HIDIOCGINPUT` must include the write bit

`HIDIOCGINPUT(len)` is `_IOC(_IOC_READ|_IOC_WRITE, 'H', 0x0A, len)`. For a 2,047-byte buffer that is `0xc7ff480a`, not `0x87ff480a`.

The call is read-write, not a pure read. The first byte of the buffer is an input to the kernel (report ID `5`). The kernel then overwrites that same buffer with the card's reply. The write bit is that contract, not an Elgato quirk and not something that moves with kernel versions.

Older kernels matched only the command number (`0x0A`) and ignored the direction bits, so the read-only encoding `0x87ff480a` used to succeed. Since commit `75d5546f60` ("HID: hidraw: tighten ioctl command parsing", September 2025), `hidraw` dispatches variable-size ioctls by direction:

- `_IOC_READ|_IOC_WRITE` reaches `HIDIOCGINPUT`.
- `_IOC_READ` only reaches the name, phys, and uniq ioctls.

A read-only `0x0A` request never gets to the card. The kernel returns `EINVAL`, which Go prints as `read HID input report: invalid argument`. The preceding output-report write can still succeed, so this is not a wrong hidraw node and not a stalled GET_REPORT.

Keep `0xc7ff480a` in `internal/audio/hidraw_linux.go` and in the fake-device test (`cmd/hd60x-audio/main_linux_test.go`). Both must match; the test does not call the kernel.

## What the tests prove—and what they do not

The tests check exact outgoing messages, both source directions, no redundant setting writes, identity rejection, malformed replies, I/O failures, locking failure, and readback disagreement. The fake device never accesses hardware. A separate `/dev/null` test exercises the real ioctl boundary and checks that a non-HID device is rejected.

To test the actual card, run `status` first, then the desired setting, and check an OBS recording with a known audio signal connected. No hardware audio-source changes are made by the test suite.

## If it says analog but OBS is silent

There are three separate links:

```text
PS5/controller audio output
    → physical 3.5 mm cable → HD60 X analog input
    → USB audio device → OBS audio source
```

Selecting analog controls only the card's internal switch. It cannot create an analog signal or send controller sound through the HDMI cable.

For controller audio, check PS5 **Output Device: Headset Connected to Controller**, **Output to Headphones: All Audio**, and headphone volume. A direct cable or suitable Chat Link arrangement must connect the controller output to the card's analog input.

In OBS, capture the **HD60 X USB audio device**, not just its video and not the PC's default microphone. A moving Elgato meter means OBS has a signal; hearing it through PC speakers additionally requires the appropriate OBS monitoring configuration. Verify a recording to distinguish monitoring from capture problems.

Hardware-dependent behavior, audible capture, and persistence across power cycles remain unverified for the Go version. It deliberately sends no firmware, EDID, or gain commands.
