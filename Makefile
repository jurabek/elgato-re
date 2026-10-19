CC ?= cc
CFLAGS ?= -O2 -std=c11 -D_GNU_SOURCE -Wall -Wextra -Werror

.PHONY: all test clean
all: hd60x-audio

hd60x-audio: hd60x-audio.c
	$(CC) $(CPPFLAGS) $(CFLAGS) $(LDFLAGS) -o $@ $< $(LDLIBS)

test-hd60x-audio: test-hd60x-audio.c hd60x-audio.c
	$(CC) $(CPPFLAGS) $(CFLAGS) $(LDFLAGS) -o $@ $< \
		-Wl,--wrap=open,--wrap=close,--wrap=flock,--wrap=write,--wrap=ioctl $(LDLIBS)

test: test-hd60x-audio
	./test-hd60x-audio

clean:
	rm -f hd60x-audio test-hd60x-audio
