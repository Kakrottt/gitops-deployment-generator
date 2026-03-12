SHELL := /bin/bash

.PHONY: build test

build:
	go build ./...

test:
	go test ./...

