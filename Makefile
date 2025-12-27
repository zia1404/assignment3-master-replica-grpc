.PHONY: run tidy

run:
	@bash scripts/run.sh

tidy:
	@go mod tidy
