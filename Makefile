# Load DB_SOURCE from app.env so you don’t have to duplicate
include app.env
export

DB_URL=$(DB_SOURCE)

migrateup:
	migrate -path db/migration -database "$(DB_URL)" -verbose up

migrateup1:
	migrate -path db/migration -database "$(DB_URL)" -verbose up 1

migratedown:
	migrate -path db/migration -database "$(DB_URL)" -verbose down

migratedown1:
	migrate -path db/migration -database "$(DB_URL)" -verbose down 1

migratereset:
	migrate -path db/migration -database "$(DB_URL)" -verbose down
	migrate -path db/migration -database "$(DB_URL)" -verbose up

migrateforce:
	migrate -path db/migration -database "$(DB_URL)" -verbose force 1

sqlc:
	sqlc generate

test:
	# For Windows PowerShell, run manually with: $env:DB_SOURCE="$(DB_URL)"; go test -v -cover ./...
	go test -v -cover ./...

server:
	go run main.go
