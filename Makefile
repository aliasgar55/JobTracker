.PHONY: run build tidy migrate

run:
	go run main.go

build:
	go build -o bin/server main.go

tidy:
	go mod tidy

migrate:
	psql $(DATABASE_URL) -c "\
		CREATE TABLE IF NOT EXISTS jobs ( \
			id SERIAL PRIMARY KEY, \
			title VARCHAR(255) NOT NULL, \
			company VARCHAR(255) NOT NULL, \
			location VARCHAR(255) NOT NULL DEFAULT '', \
			description TEXT NOT NULL DEFAULT '', \
			url TEXT NOT NULL DEFAULT '', \
			created_at TIMESTAMP NOT NULL DEFAULT NOW(), \
			updated_at TIMESTAMP NOT NULL DEFAULT NOW() \
		);"
