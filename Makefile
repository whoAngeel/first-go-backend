build:
	docker compose -f deployments/docker-compose.yml build

up:
	docker compose -f deployments/docker-compose.yml up -d

down:
	docker compose -f deployments/docker-compose.yml down

logs:
	docker compose -f deployments/docker-compose.yml logs -f

clean:
	docker compose -f deployments/docker-compose.yml down -v --remove-orphans
