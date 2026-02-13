.PHONY: generate
## Generate code from API
generate:
	go generate
	find . -type f -name "*.go" -exec sed -i "" -r 's#GIT_USER_ID#JetManiack#g' {} \;
	find . -type f -name "*.go" -exec sed -i "" -r 's#GIT_REPO_ID#go-uptrends-api#g' {} \;
	find . -type f -name "*.md" -exec sed -i "" -r 's#GIT_USER_ID#JetManiack#g' {} \;
	find . -type f -name "*.md" -exec sed -i "" -r 's#GIT_REPO_ID#go-uptrends-api#g' {} \;
	rm -f  ./git_push.sh

.PHONY: fmt
## Format code
fmt:
	go fmt ./...

.PHONY: vet
## Run go vet
vet: fmt
	go vet ./...

.PHONY: lint
## Run golangci-lint
lint: vet
	docker run --rm -v $(CURDIR):/app -w /app golangci/golangci-lint:latest golangci-lint run ./...

.PHONY: test
## Run tests
test: lint
	go test -v ./...