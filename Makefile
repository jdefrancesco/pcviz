APP := pcviz
SRC := .

.PHONY: all build run clean deps tidy test drop-cache

all: build

deps:
	go mod tidy

build:
	go build -o $(APP) $(SRC)

run:
	go run . /bin/bash

test:
	go test ./...

tidy:
	go mod tidy

static:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(APP) $(SRC)


drop-cache:
	sudo sh -c 'sync; echo 3 > /proc/sys/vm/drop_caches'

clean:
	rm -f $(APP)
