CC ?= cc
CFLAGS ?= -O2 -std=c11 -D_GNU_SOURCE -Wall -Wextra -Werror

.PHONY: all test go go-test ui install test-install clean
all: hd60x-audio

hd60x-audio: hd60x-audio.c
	$(CC) $(CPPFLAGS) $(CFLAGS) $(LDFLAGS) -o $@ $< $(LDLIBS)

test-hd60x-audio: test-hd60x-audio.c hd60x-audio.c
	$(CC) $(CPPFLAGS) $(CFLAGS) $(LDFLAGS) -o $@ $< \
		-Wl,--wrap=open,--wrap=close,--wrap=flock,--wrap=write,--wrap=ioctl $(LDLIBS)

test: test-hd60x-audio
	./test-hd60x-audio

go:
	go build -o hd60x-audio-go ./cmd/hd60x-audio
	go build -o facecam-bulk ./cmd/facecam-bulk

go-test:
	go test ./...

ui:
	go build -o hd60x-ui ./cmd/hd60x-ui

install: ui
	./install.sh

test-install:
	bash tests/test-install.sh

clean:
	rm -f hd60x-audio test-hd60x-audio hd60x-audio-go hd60x-ui facecam-bulk
