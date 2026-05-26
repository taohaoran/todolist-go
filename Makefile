.PHONY: run build install-web dev-web clean db-up db-down

# start backend (requires PostgreSQL on localhost:5432)
run:
	DB_HOST=localhost go run cmd/server/main.go

# build backend binary
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o server cmd/server/main.go

# start local PostgreSQL for development
db-up:
	docker compose up -d db

# stop local PostgreSQL
db-down:
	docker compose down

# install frontend dependencies
install-web:
	cd web && npm install

# start frontend dev server
dev-web:
	cd web && npm run dev

# build frontend for production
build-web:
	cd web && npm run build

# clean build artifacts
clean:
	rm -f server
	rm -rf web/dist
