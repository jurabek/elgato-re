#include <assert.h>
#include <stdarg.h>
#include <stdlib.h>

#define main hd60x_main
#include "hd60x-audio.c"
#undef main

static int source, writes, queries, opens, closes;
static int wrong_device, short_write, short_read, bad_status, bad_value;
static int input_error, write_error, ignore_set, locked, denied;

int __wrap_open(const char *path, int flags, ...)
{
    assert(!strcmp(path, "/dev/hidraw-test"));
    assert(flags == (O_RDWR | O_CLOEXEC | O_NOFOLLOW));
    opens++;
    if (denied) {
        errno = EACCES;
        return -1;
    }
    return 42;
}

int __wrap_close(int fd)
{
    assert(fd == 42);
    closes++;
    return 0;
}

int __wrap_flock(int fd, int operation)
{
    assert(fd == 42 && operation == (LOCK_EX | LOCK_NB));
    if (locked) {
        errno = EWOULDBLOCK;
        return -1;
    }
    return 0;
}

ssize_t __wrap_write(int fd, const void *buffer, size_t size)
{
    assert(fd == 42 && size == 7);
    const unsigned char *report = buffer;
    const unsigned char query[] = {6, 6, 7, 0x55, 1, 8, 1};
    if (short_write)
        return 6;
    if (write_error) {
        errno = EIO;
        return -1;
    }
    if (report[2] == 7) {
        assert(!memcmp(report, query, size));
        queries++;
    } else {
        unsigned char expected[] = {6, 6, 6, 0x55, 2, 8, report[6]};
        assert(!memcmp(report, expected, size) && report[6] <= 1);
        if (!ignore_set)
            source = report[6];
        writes++;
    }
    return (ssize_t)size;
}

int __wrap_ioctl(int fd, unsigned long request, ...)
{
    assert(fd == 42);
    va_list args;
    va_start(args, request);
    void *buffer = va_arg(args, void *);
    va_end(args);
    if (request == HIDIOCGRAWINFO) {
        struct hidraw_devinfo *info = buffer;
        info->bustype = BUS_USB;
        info->vendor = wrong_device ? 1 : 0x0fd9;
        info->product = 0x008a;
        return 0;
    }
    assert(request == HIDIOCGINPUT(2047));
    unsigned char *response = buffer;
    assert(response[0] == 5);
    if (input_error) {
        errno = EPIPE;
        return -1;
    }
    response[0] = bad_status ? 1 : 0;
    response[1] = bad_value ? 2 : source;
    return short_read ? 1 : 2;
}

static int run(const char *command)
{
    char *argv[] = {"hd60x-audio", "/dev/hidraw-test", (char *)command};
    return hd60x_main(3, argv);
}

int main(void)
{
    assert(run("invalid") == 1 && opens == 0);
    assert(run("status") == 0 && source == 0 && writes == 0);
    assert(run("analog") == 0 && source == 1 && writes == 1);
    assert(run("analog") == 0 && writes == 1);
    assert(run("hdmi") == 0 && source == 0 && writes == 2);
    assert(queries == 6);
    wrong_device = 1;
    assert(run("analog") == 1 && queries == 6 && writes == 2);
    wrong_device = 0;
    int *failures[] = {&short_write, &write_error, &short_read, &bad_status,
                       &bad_value, &input_error, &locked};
    for (size_t i = 0; i < sizeof(failures) / sizeof(failures[0]); i++) {
        *failures[i] = 1;
        assert(run("analog") == 1 && writes == 2);
        *failures[i] = 0;
    }
    ignore_set = 1;
    assert(run("analog") == 1 && source == 0 && writes == 3);
    assert(opens == closes);
    denied = 1;
    assert(run("status") == 1 && opens == closes + 1);
    puts("All tests passed (mock HID transport; no hardware accessed).");
    return 0;
}
