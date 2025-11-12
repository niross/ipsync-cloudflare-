SHELL := /bin/bash

.PHONY: build-amd64
build-amd64:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/ipsync-cf .
