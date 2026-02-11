.PHONY: build

build:
	cd buy-btc && GOOS=linux GOARCH=arm64 go build -o bootstrap .
	sam build