.PHONY: all go go-test select install test-install clean
all: go select

go:
	go build -o hd60x-audio-go ./cmd/hd60x-audio
	go build -o facecam-bulk ./cmd/facecam-bulk

go-test:
	go test ./...

select:
	go build -o hd60x-select ./cmd/hd60x-select

install: select
	./install.sh

test-install:
	bash tests/test-install.sh

clean:
	rm -f hd60x-audio-go hd60x-select facecam-bulk
