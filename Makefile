DATABASE_URL      ?= postgres://myjob:myjob@localhost:5432/myjob?sslmode=disable
TEST_DATABASE_URL ?= postgres://myjob:myjob@localhost:5432/myjob_test?sslmode=disable

.PHONY: db-up db-down run mcp web test test-unit lint

db-up:        ## sobe o Postgres no Docker
	docker compose up -d --wait postgres

db-down:      ## derruba o Postgres (os dados ficam no volume)
	docker compose down

run:          ## roda a API (aplica as migrations ao subir)
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

mcp:          ## servidor MCP via stdio (o Claude Code sobe sozinho pelo .mcp.json)
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/mcp

web:          ## sobe o frontend em http://localhost:5173
	cd web && npm install && npm run dev

test:         ## testes de unidade e de integração
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race -count=1 ./...

test-unit:    ## só os testes que não precisam de banco
	cd backend && go test -count=1 ./...

lint:
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
