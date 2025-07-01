SWAGGER_FILE := api/swagger.yml

.PHONY: generate clean

generate:
	@echo "🔧 Generating model structs..."
	oapi-codegen -generate types \
		-package api \
		-o internal/api/structs.go \
		$(SWAGGER_FILE)


	@echo "🔧 Generating Echo wrapper and route registration..."
	oapi-codegen -generate echo-server \
		-package api \
		-o internal/api/server.go \
		$(SWAGGER_FILE)

	@echo "Done generating code!"

clean:
	@rm -f internal/api/structs.go internal/api/server.go
	@echo "Cleaned generated files."
