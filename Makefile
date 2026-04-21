.PHONY: start-infra stop-infra restart-infra logs-infra

start-infra:
	docker compose up -d

stop-infra:
	docker compose down

restart-infra:
	docker compose down && docker compose up -d

logs-infra:
	docker compose logs -f
