
.PHONY: build
build:
	@echo "building..."
	@go build -o ./bin/seedlo .

.PHONY: run 
run: build
	@./bin/seedlo

.PHONY: clean 
clean:
	@echo "cleaning..."
	@go clean
	@rm -f ./bin/*
