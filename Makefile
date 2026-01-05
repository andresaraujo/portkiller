.PHONY: build run clean install

build:
	go build -o portkiller ./cmd/portkiller

run: build
	./portkiller

clean:
	rm -f portkiller

install: build
	cp portkiller /usr/local/bin/

deps:
	go mod tidy

# thi is a test
