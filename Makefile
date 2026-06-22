MIGRATE=migrate
DB_URL=postgres://postgres:postgres@localhost:5432/eventure?sslmode=disable

up:
	$(MIGRATE) -path migrations -database "$(DB_URL)" up

down:
	$(MIGRATE) -path migrations -database "$(DB_URL)" down

force:
	$(MIGRATE) -path migrations -database "$(DB_URL)" force 1