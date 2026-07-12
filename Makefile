.PHONY: build run clean

build:
	go build -o ns ./cmd/main.go

run: build
	sudo ./ns

clean:
	rm -f ns ns.db
