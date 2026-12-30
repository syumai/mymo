PLATFORM ?= darwin/universal
MYGO_VERSION = $(shell go list -m -f '{{.Version}}' github.com/egoist/mygo)
MYGO = go run github.com/egoist/mygo/cmd/mygo@$(MYGO_VERSION)

.PHONY: icon prepare run test smoke package clean
prepare: .build/prepared

.build/prepared: LICENSE go.mod go.sum scripts/prepare.mjs scripts/localize.mjs $(wildcard upstream/*) resources/icon.png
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
	rm -rf .build dist go.work go.work.sum

VERSION ?= $(shell node -p 'require("./mygo.json").version')
TARGETS = darwin/amd64,darwin/arm64,darwin/universal,windows/amd64,windows/arm64,linux/amd64,linux/arm64

.PHONY: build-kit packages
build-kit: prepare
	sh scripts/build-kit.sh "$(VERSION)"

packages: build-kit
	$(MYGO) build -platform $(TARGETS) -version $(VERSION)
	node scripts/collect.mjs $(VERSION)

.PHONY: signed-packages release
signed-packages: build-kit
	@test -n "$$MYGO_UPDATER_PRIVATE_KEY" || { echo "Missing MyGo update signing key"; exit 1; }
	$(MYGO) build -platform $(TARGETS) -version $(VERSION)
	node scripts/collect.mjs $(VERSION) --updates

release:
	@git describe --tags --exact-match --match 'v[0-9]*' HEAD | grep -Ex 'v[0-9]+\.[0-9]+\.[0-9]+'
	$(MAKE) test smoke
	$(MAKE) signed-packages VERSION=$$(git describe --tags --exact-match HEAD | cut -c2-)
	MO_VERSION=$$(go list -m -f '{{.Version}}' github.com/k1LoW/mo) goreleaser release --clean
