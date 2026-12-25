PLATFORM ?= darwin/universal
MYGO_VERSION = $(shell go list -m -f '{{.Version}}' github.com/egoist/mygo)
MYGO = go run github.com/egoist/mygo/cmd/mygo@$(MYGO_VERSION)

.PHONY: icon prepare run test smoke package clean
prepare: .build/prepared

.build/prepared: go.mod go.sum scripts/prepare.mjs $(wildcard upstream/*) resources/icon.png
	rm -f $@
	node scripts/prepare.mjs
	touch $@

icon: prepare
	node scripts/icon.mjs

run: prepare
	go run . $(FILES)

test: prepare
	go test ./...
	go vet ./...

smoke: prepare
	go run -tags smoke .

package: prepare
	$(MYGO) build -platform $(PLATFORM) $(FLAGS)

clean:
	rm -rf .build dist
