.PHONY: build test install screenshots clean

build: ## build ./ackyedit
	go build -o ackyedit .

test: ## run all tests
	go test ./...

install: ## install ackyedit into $$GOPATH/bin
	go install .

screenshots: ## regenerate the README screenshots from the real renderer
	SCREENSHOTS=$(CURDIR)/docs/images go test ./internal/editor -run Screenshots -count=1

clean:
	rm -f ackyedit
