// Package companies é dono da tabela companies. Outros módulos usam o
// Service, nunca a tabela diretamente.
package companies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"myjob-hub/backend/internal/platform/httpx"
)

type Company struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Website   *string   `json:"website,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service { return &Service{db: db} }

const cols = "id, name, website, created_at"

func scan(row pgx.Row) (Company, error) {
	var c Company
	err := row.Scan(&c.ID, &c.Name, &c.Website, &c.CreatedAt)
	return c, err
}

// FindOrCreate devolve a empresa com esse nome (sem diferenciar maiúsculas),
// criando-a se ainda não existir.
func (s *Service) FindOrCreate(ctx context.Context, name string) (Company, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Company{}, &httpx.ValidationError{Field: "company", Message: "obrigatório"}
	}
	// O DO UPDATE sem efeito faz o RETURNING devolver a linha existente.
	row := s.db.QueryRow(ctx, `
		INSERT INTO companies (name) VALUES ($1)
		ON CONFLICT (lower(name)) DO UPDATE SET name = companies.name
		RETURNING `+cols, name)
	c, err := scan(row)
	if err != nil {
		return Company{}, fmt.Errorf("find or create company: %w", err)
	}
	return c, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Company, error) {
	c, err := scan(s.db.QueryRow(ctx, `SELECT `+cols+` FROM companies WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Company{}, httpx.ErrNotFound
	}
	return c, err
}

// ByIDs busca várias empresas de uma vez, indexadas pelo id.
func (s *Service) ByIDs(ctx context.Context, ids []int64) (map[int64]Company, error) {
	out := make(map[int64]Company, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.db.Query(ctx, `SELECT `+cols+` FROM companies WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out[c.ID] = c
	}
	return out, rows.Err()
}

func (s *Service) List(ctx context.Context) ([]Company, error) {
	rows, err := s.db.Query(ctx, `SELECT `+cols+` FROM companies ORDER BY lower(name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Company{}
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Routes registra os endpoints do módulo.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/companies", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.List(r.Context())
		if err != nil {
			httpx.Error(w, err)
			return
		}
		httpx.JSON(w, http.StatusOK, list)
	})
}
