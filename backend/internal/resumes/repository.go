package resumes

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"myjob-hub/backend/internal/platform/httpx"
)

// Store é a persistência do módulo.
type Store interface {
	List(ctx context.Context, track string) ([]Resume, error)
	Get(ctx context.Context, id int64) (Resume, error)
	Create(ctx context.Context, in ResumeInput) (Resume, error)
	Update(ctx context.Context, id int64, in ResumeInput) (Resume, error)
	Delete(ctx context.Context, id int64) error

	ListTailored(ctx context.Context, status string) ([]Tailored, error)
	GetTailored(ctx context.Context, id int64) (Tailored, error)
	Request(ctx context.Context, applicationID int64, in RequestInput) (Tailored, error)
	Save(ctx context.Context, in SaveInput, track string) (Tailored, error)
	EditTailored(ctx context.Context, id int64, content string) (Tailored, error)
	DeleteTailored(ctx context.Context, id int64) error
}

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore { return &PostgresStore{db: db} }

const (
	resumeCols   = `id, title, track, language, content, created_at, updated_at`
	tailoredCols = `id, application_id, base_resume_id, track, status, job_description, content, notes, fit, created_at, updated_at`
)

func scanResume(row pgx.CollectableRow) (Resume, error) {
	var r Resume
	err := row.Scan(&r.ID, &r.Title, &r.Track, &r.Language, &r.Content, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func scanTailored(row pgx.CollectableRow) (Tailored, error) {
	var t Tailored
	var fit []FitItem
	err := row.Scan(&t.ID, &t.ApplicationID, &t.BaseResumeID, &t.Track, &t.Status,
		&t.JobDescription, &t.Content, &t.Notes, &fit, &t.CreatedAt, &t.UpdatedAt)
	t.Fit = newFit(fit)
	return t, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// one roda a consulta e lê uma linha; nenhuma linha vira ErrNotFound.
func one[T any](ctx context.Context, db querier, scan pgx.RowToFunc[T], sql string, args ...any) (T, error) {
	var zero T
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return zero, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, httpx.ErrNotFound
	}
	return v, err
}

func (s *PostgresStore) List(ctx context.Context, track string) ([]Resume, error) {
	rows, err := s.db.Query(ctx, `SELECT `+resumeCols+` FROM resumes
		WHERE $1 = '' OR track = $1 ORDER BY updated_at DESC, id DESC`, track)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanResume)
}

func (s *PostgresStore) Get(ctx context.Context, id int64) (Resume, error) {
	return one(ctx, s.db, scanResume, `SELECT `+resumeCols+` FROM resumes WHERE id = $1`, id)
}

func (s *PostgresStore) Create(ctx context.Context, in ResumeInput) (Resume, error) {
	return one(ctx, s.db, scanResume, `INSERT INTO resumes (title, track, language, content)
		VALUES ($1, $2, $3, $4) RETURNING `+resumeCols, in.Title, in.Track, in.Language, in.Content)
}

func (s *PostgresStore) Update(ctx context.Context, id int64, in ResumeInput) (Resume, error) {
	return one(ctx, s.db, scanResume, `UPDATE resumes
		SET title = $2, track = $3, language = $4, content = $5, updated_at = now()
		WHERE id = $1 RETURNING `+resumeCols, id, in.Title, in.Track, in.Language, in.Content)
}

func (s *PostgresStore) Delete(ctx context.Context, id int64) error {
	return s.delete(ctx, `DELETE FROM resumes WHERE id = $1`, id)
}

// ListTailored: pedidos em aberto vêm em ordem de chegada; a lista completa, do mais novo ao mais antigo.
func (s *PostgresStore) ListTailored(ctx context.Context, status string) ([]Tailored, error) {
	order := "id DESC"
	if status == StatusPending {
		order = "id"
	}
	rows, err := s.db.Query(ctx, `SELECT `+tailoredCols+` FROM tailored_resumes
		WHERE $1 = '' OR status = $1 ORDER BY `+order, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanTailored)
}

func (s *PostgresStore) GetTailored(ctx context.Context, id int64) (Tailored, error) {
	return one(ctx, s.db, scanTailored, `SELECT `+tailoredCols+` FROM tailored_resumes WHERE id = $1`, id)
}

func (s *PostgresStore) Request(ctx context.Context, applicationID int64, in RequestInput) (Tailored, error) {
	return one(ctx, s.db, scanTailored, `
		INSERT INTO tailored_resumes (application_id, track, job_description)
		VALUES ($1, $2, NULLIF($3, ''))
		ON CONFLICT (application_id) WHERE status = 'pending'
		DO UPDATE SET track = EXCLUDED.track, job_description = EXCLUDED.job_description, updated_at = now()
		RETURNING `+tailoredCols, applicationID, in.Track, in.JobDescription)
}

func (s *PostgresStore) Save(ctx context.Context, in SaveInput, track string) (Tailored, error) {
	var out Tailored
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var err error
		out, err = one(ctx, tx, scanTailored, `
			UPDATE tailored_resumes SET status = 'ready', base_resume_id = $2, track = $3,
				content = $4, notes = NULLIF($5, ''), fit = $6, updated_at = now()
			WHERE application_id = $1 AND status = 'pending'
			RETURNING `+tailoredCols, in.ApplicationID, in.BaseResumeID, track, in.Content, in.Notes, in.Fit)
		if !errors.Is(err, httpx.ErrNotFound) {
			return err
		}
		out, err = one(ctx, tx, scanTailored, `
			INSERT INTO tailored_resumes (application_id, base_resume_id, track, status, content, notes, fit)
			VALUES ($1, $2, $3, 'ready', $4, NULLIF($5, ''), $6)
			RETURNING `+tailoredCols, in.ApplicationID, in.BaseResumeID, track, in.Content, in.Notes, in.Fit)
		return err
	})
	return out, err
}

func (s *PostgresStore) EditTailored(ctx context.Context, id int64, content string) (Tailored, error) {
	return one(ctx, s.db, scanTailored, `UPDATE tailored_resumes SET content = $2, updated_at = now()
		WHERE id = $1 AND status = 'ready' RETURNING `+tailoredCols, id, content)
}

func (s *PostgresStore) DeleteTailored(ctx context.Context, id int64) error {
	return s.delete(ctx, `DELETE FROM tailored_resumes WHERE id = $1`, id)
}

func (s *PostgresStore) delete(ctx context.Context, sql string, id int64) error {
	tag, err := s.db.Exec(ctx, sql, id)
	if err == nil && tag.RowsAffected() == 0 {
		return httpx.ErrNotFound
	}
	return err
}
