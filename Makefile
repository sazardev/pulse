LARAVEL ?= laravel
APP_URL ?= http://127.0.0.1:8000

.PHONY: help dev serve build test vet fmt check migrate fresh seed route list token deploy restart tunnel logs down up

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

dev: ## Servidor + queue worker + Vite
	$(LARAVEL) dev

serve: ## Solo el servidor HTTP
	$(LARAVEL) serve --port 8000

build: ## Compila el binario y el frontend de producción
	npm run build
	go build -o app .

test: ## Ejecuta la suite completa
	go test ./... -count=1

vet: ## Análisis estático de Go
	go vet ./...
	gofmt -l .

check: ## Tipos y lint del frontend
	npm run types:check
	npm run check

migrate: ## Aplica migraciones pendientes
	$(LARAVEL) migrate

fresh: ## Reconstruye la base de datos con datos demo
	$(LARAVEL) migrate:fresh --seed --force

seed: ## Siembra datos demo
	$(LARAVEL) db:seed --force

route: ## Lista las rutas
	$(LARAVEL) route:list

list: ## Lista los comandos disponibles
	$(LARAVEL) list

token: ## Emite un token de API: make token EMAIL=tu@email
	$(LARAVEL) token:issue $(EMAIL)

deploy: build ## Compila y reinicia el servicio de producción
	systemctl --user restart pulse-app

restart: ## Reinicia el servicio de producción
	systemctl --user restart pulse-app

tunnel: ## Reinicia el túnel de Cloudflare
	systemctl --user restart pulse-tunnel

logs: ## Sigue los logs del servicio
	journalctl --user -u pulse-app -f

down: ## Activa el modo mantenimiento
	$(LARAVEL) down

up: ## Desactiva el modo mantenimiento
	$(LARAVEL) up
