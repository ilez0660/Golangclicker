include .env
export

export PROJECT_ROOT=$(shell pwd)


dc-close:
	@docker compose down
env-up:
	@docker compose up -d postgres && \
	make env-postgres-port-forward && \
	docker compose up -d Redis && \
	make env-redis-port-forward
env-down:
	@docker compose down postgres && \
	make env-postgres-port-close && \
	docker compose down Redis && \
	make env-redis-port-close
env-cleanup:
	@read -p "Очистить все volume файлы окружения? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down postgres port-forwarder && \
		rm -rf out/pgdata && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

env-postgres-port-forward:
	@docker compose up -d postgres-port-forwarder
env-postgres-port-close:
	@docker compose down postgres-port-forwarder
env-redis-port-forward:
	@docker compose up -d redis-port-forwarder
env-redis-port-close:
	@docker compose down redis-port-forwarder
migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "seq is empty. make migrate-create seq=init";\
		exit 1; \
	fi; \
	mkdir -p migrations; \
	docker compose run --rm click-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)" 
migrate-up:
	@make migrate-actions action=up
migrate-down:
	@make migrate-actions action=down
migrate-actions:
	@if [ -z "$(action)" ]; then \
		echo "action is empty. make click-migrate-actions action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm click-postgres-migrate \
		-path /migrations \
		-database "postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres:5432/${POSTGRES_DB}?sslmode=disable" \
		"$(action)"
start-clicker:
	@export LOGGER_FOLDER="${PROJECT_ROOT}/out/logs" && \
	export POSTGRES_HOST=localhost && \
	export REDIS=127.0.0.1 && \
	go mod tidy && \
	go run Server/cmd/clicker/main.go