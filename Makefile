APP := nurimat
MODULE := github.com/IMetZach/NuriMat
VERSION := $(shell cat VERSION)
LDFLAGS := -X $(MODULE)/internal/app.version=$(VERSION)
CMD := ./cmd/nurimat
export CGO_ENABLED := 0
GO_TAGS := goolm

.PHONY: build run test lint tidy clean

build:
	go build -tags $(GO_TAGS) -ldflags "$(LDFLAGS)" -o bin/$(APP) $(CMD)
	cp VERSION bin/VERSION

run: build
	./bin/$(APP)

test:
	go test -tags $(GO_TAGS) ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || go vet -tags $(GO_TAGS) ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
