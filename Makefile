
.PHONY: build
build:
	@go build -o ./bin/seedlo ./cmd/seedlo

.PHONY: run 
run: build
	@./bin/seedlo

.PHONY: clean 
clean:
	@go clean
	@rm -f ./bin/*
