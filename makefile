# Hourglass: the Go sim, its wasm build, and the site (web/) that runs it.
#
#   make web       build the site into web/dist
#   make web-dev   run the site locally, rebuilding as you edit
#   make test      the Go tests, then the site's checks and tests

# Recursive wildcard function. Needs to be '=' instead of ':=' because of recursion.
rwildcard = $(foreach d,$(wildcard $(1:=/*)),$(call rwildcard,$d,$2) $(filter $(subst *,%,$2),$d))
GOROOT := $(shell go env GOROOT)
# Go 1.24 moved wasm_exec.js from misc/wasm to lib/wasm.
WASM_EXEC := $(firstword $(wildcard $(GOROOT)/lib/wasm/wasm_exec.js) $(GOROOT)/misc/wasm/wasm_exec.js)
SIM_SRC := $(filter-out sim/core/items/all_items.go, $(call rwildcard,sim,*.go))

# The site: React and Vite, with the sim's wasm and Go's loader for it in web/public/sim.
WEB_SIM := web/public/sim

.PHONY: web web-sim web-dev web-test
web: web-sim web/node_modules
	cd web && npm run build
	cp LICENSE web/dist/LICENSE

web-sim: $(WEB_SIM)/lib.wasm $(WEB_SIM)/wasm_exec.js

web-dev: web-sim web/node_modules
	cd web && npm run dev

web-test: web/node_modules
	cd web && npx tsc -b && npx vitest run

web/node_modules: web/package-lock.json
	cd web && npm ci
	touch $@

$(WEB_SIM)/lib.wasm: sim/core/proto/api.pb.go $(SIM_SRC) $(wildcard sim/coac/webdata/*)
	mkdir -p $(@D)
	GOOS=js GOARCH=wasm go build -o $@ ./sim/wasm/

$(WEB_SIM)/wasm_exec.js: $(WASM_EXEC)
	mkdir -p $(@D)
	cp '$<' $@

# Rebuild the protobuf generated code.
.PHONY: proto
proto: sim/core/proto/api.pb.go

sim/core/proto/api.pb.go: proto/*.proto
	protoc -I=./proto --go_out=./sim/core ./proto/*.proto

# The command-line sim.
.PHONY: wowsimcli
wowsimcli: sim/core/proto/api.pb.go
	go build -o wowsimcli --tags=with_db ./cmd/wowsimcli

# Only useful for building the lib on a host platform that matches the target platform
.PHONY: locallib
locallib: sim/core/proto/api.pb.go
	go build -buildmode=c-shared -o wowsimwotlk.so --tags=with_db ./sim/lib/library.go

.PHONY: items
items: sim/core/items/all_items.go sim/core/proto/api.pb.go

sim/core/items/all_items.go: $(call rwildcard,tools/database,*.go) $(call rwildcard,sim/core/proto,*.go)
	go run tools/database/gen_db/*.go -outDir=./assets -gen=db

.PHONY: test go-test
test: go-test web-test

go-test: sim/core/proto/api.pb.go
	go test --tags=with_db ./sim/...

.PHONY: update-tests
update-tests:
	find . -name "*.results" -type f -delete
	find . -name "*.results.tmp" -exec bash -c 'cp "$$1" "$${1%.results.tmp}".results' _ {} \;

.PHONY: fmt
fmt:
	gofmt -w ./sim
	gofmt -w ./tools

# One-time setup: the pre-commit hook that runs gofmt.
.PHONY: setup
setup:
	cp pre-commit .git/hooks
	chmod +x .git/hooks/pre-commit

.PHONY: clean
clean:
	rm -f sim/core/proto/*.pb.go wowsimcli wowsimwotlk.so wowsimwotlk.h
	rm -rf web/dist web/public/sim
	find . -name "*.results.tmp" -type f -delete
