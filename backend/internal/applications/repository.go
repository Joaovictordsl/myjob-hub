package applications

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/status"
)

// Store é a persistência do módulo. A interface deixa o Service testável
// sem banco.
type Store interface {
	Create(ctx context.Context, companyID int64, st status.Status, f Fields) (Application, error)
	Get(ctx context.Context, id int64) (Application, error)
	List(ctx context.Context, f Filter) ([]Application, error)
	Update(ctx context.Context, id int64, companyID *int64, f Fields) (Application, error)
	Delete(ctx context.Context, id int64) error
	ChangeStatus(ctx context.Context, id int64, to status.Status, note string) (Application, error)
	History(ctx context.Context, id int64) ([]HistoryEntry, error)
}

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore { return &PostgresStore{db: db} }

const selectCols = `id, company_id, role, job_url, location, work_model::text, salary_min, salary_max,
	currency, source, notes, status, applied_at::text, created_at, updated_at, description`

func scanApp(row pgx.Row) (Application, error) {
	var a Application
	err := row.Scan(&a.ID, &a.CompanyID, &a.Role, &a.JobURL, &a.Location, &a.WorkModel,
		&a.SalaryMin, &a.SalaryMax, &a.Currency, &a.Source, &a.Notes, &a.Status,
		&a.AppliedAt, &a.CreatedAt, &a.UpdatedAt, &a.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, httpx.ErrNotFound
	}
	return a, err
}

// Create insere a candidatura e o primeiro registro do histórico na mesma transação.
func (s *PostgresStore) Create(ctx context.Context, companyID int64, st status.Status, f Fields) (Application, error) {
	var app Application
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var err error
		app, err = scanApp(tx.QueryRow(ctx, `
			INSERT INTO applications
				(company_id, role, job_url, location, work_model, salary_min, salary_max,
				 currency, source, notes, status, applied_at, description)
			VALUES ($1, $2, $3, $4, $5::work_model, $6, $7, $8, $9, $10, $11::application_status,
				COALESCE($12::date, CASE WHEN $11::application_status <> 'interest' THEN current_date END), $13)
			RETURNING `+selectCols,
			companyID, *f.Role, f.JobURL, f.Location, f.WorkModel, f.SalaryMin, f.SalaryMax,
			f.Currency, f.Source, f.Notes, st, f.AppliedAt, f.Description))
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO status_history (application_id, from_status, to_status) VALUES ($1, NULL, $2)`,
			app.ID, st)
		return err
	})
	if err != nil {
		return Application{}, fmt.Errorf("criando candidatura: %w", err)
	}
	return app, nil
}

func (s *PostgresStore) Get(ctx context.Context, id int64) (Application, error) {
	return scanApp(s.db.QueryRow(ctx, `SELECT `+selectCols+` FROM applications WHERE id = $1`, id))
}

func (s *PostgresStore) List(ctx context.Context, f Filter) ([]Application, error) {
	var (
		where []string
		args  []any
	)
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != nil {
		add("status = $%d", *f.Status)
	}
	if f.CompanyID != nil {
		add("company_id = $%d", *f.CompanyID)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		add("role ILIKE '%%' || $%d || '%%'", q)
	}
	sql := `SELECT ` + selectCols + ` FROM applications`
	if len(where) > 0 {
		sql += " WHERE " + strings.Join(where, " AND ")
	}
	sql += " ORDER BY updated_at DESC, id DESC"

	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Application{}
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Update altera só os campos informados (COALESCE mantém os demais).
func (s *PostgresStore) Update(ctx context.Context, id int64, companyID *int64, f Fields) (Application, error) {
	return scanApp(s.db.QueryRow(ctx, `
		UPDATE applications SET
			company_id = COALESCE($2, company_id),
			role       = COALESCE($3, role),
			job_url    = COALESCE($4, job_url),
			location   = COALESCE($5, location),
			work_model = COALESCE($6::work_model, work_model),
			salary_min = COALESCE($7, salary_min),
			salary_max = COALESCE($8, salary_max),
			currency   = COALESCE($9, currency),
			source     = COALESCE($10, source),
			notes      = COALESCE($11, notes),
			applied_at = COALESCE($12::date, applied_at),
			description = COALESCE($13, description),
			updated_at = now()
		WHERE id = $1
		RETURNING `+selectCols,
		id, companyID, f.Role, f.JobURL, f.Location, f.WorkModel, f.SalaryMin, f.SalaryMax,
		f.Currency, f.Source, f.Notes, f.AppliedAt, f.Description))
}

func (s *PostgresStore) Delete(ctx context.Context, id int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM applications WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

// ChangeStatus muda a fase e grava o histórico na mesma transação. Ao ir para
// "applied" sem data de candidatura, usa a data de hoje.
func (s *PostgresStore) ChangeStatus(ctx context.Context, id int64, to status.Status, note string) (Application, error) {
	var app Application
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var from status.Status
		err := tx.QueryRow(ctx, `SELECT status FROM applications WHERE id = $1 FOR UPDATE`, id).Scan(&from)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.ErrNotFound
		}
		if err != nil {
			return err
		}
		app, err = scanApp(tx.QueryRow(ctx, `
			UPDATE applications SET
				status = $2::application_status,
				applied_at = CASE WHEN applied_at IS NULL AND $2::application_status <> 'interest' THEN current_date ELSE applied_at END,
				updated_at = now()
			WHERE id = $1
			RETURNING `+selectCols, id, to))
		if err != nil {
			return err
		}
		if from == to {
			return nil // nada mudou, não polui o histórico
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO status_history (application_id, from_status, to_status, note) VALUES ($1, $2, $3, NULLIF($4, ''))`,
			id, from, to, note)
		return err
	})
	return app, err
}

func (s *PostgresStore) History(ctx context.Context, id int64) ([]HistoryEntry, error) {
	if _, err := s.Get(ctx, id); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, from_status, to_status, note, changed_at
		FROM status_history WHERE application_id = $1
		ORDER BY changed_at, id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HistoryEntry{}
	for rows.Next() {
		var h HistoryEntry
		if err := rows.Scan(&h.ID, &h.FromStatus, &h.ToStatus, &h.Note, &h.ChangedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
