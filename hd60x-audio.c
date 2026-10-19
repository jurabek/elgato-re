#include <errno.h>
#include <fcntl.h>
#include <linux/hidraw.h>
#include <linux/input.h>
#include <stdio.h>
#include <string.h>
#include <sys/file.h>
#include <sys/ioctl.h>
#include <unistd.h>

static int send_report(int fd, const unsigned char *report, size_t size)
{
    ssize_t sent = write(fd, report, size);
    if (sent == (ssize_t)size)
        return 0;
    if (sent >= 0)
        errno = EIO;
    perror("HID output report");
    return -1;
}

static int get_source(int fd)
{
    const unsigned char query[] = {6, 6, 7, 0x55, 1, 8, 1};
    /* The Rev.2 stalls smaller GET_REPORT requests, despite its HID descriptor. */
    unsigned char response[2047] = {5};
    if (send_report(fd, query, sizeof(query)) < 0)
        return -1;
    int size = ioctl(fd, HIDIOCGINPUT(sizeof(response)), response);
    if (size < 0) {
        perror("HID input report (requires Linux 5.11 or newer)");
        return -1;
    }
    if (size != 2 || response[0] != 0 || response[1] > 1) {
        fprintf(stderr, "Unexpected audio-source response; refusing to continue\n");
        return -1;
    }
    return response[1];
}

int main(int argc, char **argv)
{
    if (argc != 3 || (strcmp(argv[2], "analog") &&
                     strcmp(argv[2], "hdmi") && strcmp(argv[2], "status"))) {
        fprintf(stderr, "Usage: %s /dev/hidrawN analog|hdmi|status\n", argv[0]);
        return 1;
    }
    int fd = open(argv[1], O_RDWR | O_CLOEXEC | O_NOFOLLOW);
    if (fd < 0) {
        perror(argv[1]);
        return 1;
    }
    int result = 1;
    struct hidraw_devinfo info = {0};
    if (ioctl(fd, HIDIOCGRAWINFO, &info) < 0) {
        perror("HID device identity");
        goto done;
    }
    /* shortcut: only the observed HD60 X Rev.2, trace other revisions before adding IDs. */
    if (info.bustype != BUS_USB || info.vendor != 0x0fd9 || info.product != 0x008a) {
        fprintf(stderr, "Refusing device: expected USB HD60 X Rev.2 (0fd9:008a)\n");
        goto done;
    }
    if (flock(fd, LOCK_EX | LOCK_NB) < 0) {
        perror("Device lock (another copy may be running)");
        goto done;
    }
    int current = get_source(fd);
    if (current < 0)
        goto done;
    if (strcmp(argv[2], "status")) {
        int wanted = !strcmp(argv[2], "analog");
        if (wanted != current) {
            unsigned char report[] = {6, 6, 6, 0x55, 2, 8, (unsigned char)wanted};
            if (send_report(fd, report, sizeof(report)) < 0)
                goto done;
            current = get_source(fd);
            if (current < 0)
                goto done;
            if (current != wanted) {
                fprintf(stderr, "Audio source did not change; readback disagrees\n");
                goto done;
            }
        }
    }
    puts(current ? "analog" : "hdmi");
    result = 0;
done:
    close(fd);
    return result;
}
