.PHONY: all frontend backend clean cross-arm64 dev

BINARY=mikgost-ctl
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

all: frontend backend

frontend:
	cd web && npm install && npm run build
	rm -rf cmd/mikgost-ctl/dist
	cp -r web/dist cmd/mikgost-ctl/dist

backend: frontend
	go build -o $(BINARY) ./cmd/mikgost-ctl

cross-arm64: frontend
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
	  go build -buildmode=pie -trimpath \
	  -ldflags='-s -w -X main.version=$(VERSION)' \
	  -o $(BINARY)-arm64 ./cmd/mikgost-ctl

dev:
	cd web && npm run dev &
	go run ./cmd/mikgost-ctl --dev-mode --bind 127.0.0.1:8443

clean:
	rm -f $(BINARY) $(BINARY)-arm64
	rm -rf web/dist cmd/mikgost-ctl/dist web/node_modules

deploy: cross-arm64
	scp $(BINARY)-arm64 nicholas@192.168.1.226:/tmp/mikgost-ctl
	ssh nicholas@192.168.1.226 'sudo mv /tmp/mikgost-ctl /usr/local/bin/ && sudo systemctl restart mikgost-ctl'

test:
	go test ./internal/... -v -count=1
	cd web && npm run type-check 2>/dev/null || true
