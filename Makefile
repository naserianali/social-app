.PHONY: clear-swag swag-init

clear-swag:
			@echo "clearing docs directory... "
			del /Q docs\* 2>null || exit 0

swag-init: clear-swag
		@echo "Generate documentation..."
		swag init -g main.go

