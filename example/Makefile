.PHONY: codegen run test

codegen: ## Пересобрать internal/generated из api/schema.yaml
	@go tool codegen -spec api/schema.yaml -out internal/generated/api/schema -module example

run: ## API на :8080
	@go run .

test:
	@go test ./...
