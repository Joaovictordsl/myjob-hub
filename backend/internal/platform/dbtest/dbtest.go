// Package dbtest prepara o Postgres dos testes de integração.
package dbtest

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"myjob-hub/backend/internal/platform/database"
)

// Open devolve o banco de teste migrado e vazio, ou pula o teste se
// TEST_DATABASE_URL não estiver definida. O go test roda pacotes em paralelo e
// todos usam o mesmo banco, então uma trava do Postgres garante um por vez.
func Open(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	conn, err := db.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock(4242)`)
		conn.Release()
	})
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(4242)`); err != nil {
		t.Fatal(err)
	}

	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE submissions, tailored_resumes, resumes, status_history, applications, companies
		RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	return db
}
