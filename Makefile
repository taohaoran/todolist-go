.PHONY: run build install-web dev-web clean

# start backend
run:
	go run cmd/server/main.go

# build backend binary
build:
	go build -o server cmd/server/main.go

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
