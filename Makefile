.PHONY: run swagger build seed clean

run:
	go run ./main.go

swagger:
	swag init -g main.go --output ./docs --parseDependency

build: swagger
	go build -o hotel-api ./main.go

seed:
	go run ./cmd/seed/main.go

clean:
	rm -f hotel.db
	rm -rf docs/
