package submissions

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"myjob-hub/backend/internal/platform/httpx"
)

// Store é a persistência do módulo.
type Store interface {
	List(ctx context.Context, status string) ([]Submission, error)
	Get(ctx context.Context, applicationID int64) (Submission, error)
	SaveForm(ctx context.Context, applicationID int64, questions []Question) (Submission, error)
	Request(ctx context.Context, applicationID, tailoredResumeID int64, questions []Question) (Submission, error)
	Finish(ctx context.Context, applicationID int64, status, note string) (Submission, error)
}

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore { return &PostgresStore{db: db} }

const cols = `application_id, tailored_resume_id, status, questions, note, created_at, updated_at`

func scan(row pgx.CollectableRow) (Submission, error) {
	var s Submission
	err := row.Scan(&s.ApplicationID, &s.TailoredResumeID, &s.Status, &s.Questions, &s.Note, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

func (s *PostgresStore) one(ctx context.Context, sql string, args ...any) (Submission, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return Submission{}, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, httpx.ErrNotFound
	}
	return out, err
}

func (s *PostgresStore) List(ctx context.Context, status string) ([]Submission, error) {
	rows, err := s.db.Query(ctx, `SELECT `+cols+` FROM submissions
		WHERE $1 = '' OR status = $1 ORDER BY updated_at, application_id`, status)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func (s *PostgresStore) Get(ctx context.Context, applicationID int64) (Submission, error) {
	return s.one(ctx, `SELECT `+cols+` FROM submissions WHERE application_id = $1`, applicationID)
}

// SaveForm não mexe em candidaturas na fila ou já enviadas.
func (s *PostgresStore) SaveForm(ctx context.Context, applicationID int64, questions []Question) (Submission, error) {
	if questions == nil {
		questions = []Question{}
	}
	return s.one(ctx, `INSERT INTO submissions (application_id, questions) VALUES ($1, $2)
		ON CONFLICT (application_id) DO UPDATE SET questions = EXCLUDED.questions, updated_at = now()
		WHERE submissions.status IN ('draft', 'needs_input')
		RETURNING `+cols, applicationID, questions)
}

func (s *PostgresStore) Request(ctx context.Context, applicationID, tailoredResumeID int64, questions []Question) (Submission, error) {
	if questions == nil {
		questions = []Question{}
	}
	return s.one(ctx, `INSERT INTO submissions (application_id, tailored_resume_id, status, questions)
		VALUES ($1, $2, 'requested', $3)
		ON CONFLICT (application_id) DO UPDATE SET tailored_resume_id = EXCLUDED.tailored_resume_id,
			status = 'requested', questions = EXCLUDED.questions, note = NULL, updated_at = now()
		WHERE submissions.status <> 'submitted'
		RETURNING `+cols, applicationID, tailoredResumeID, questions)
}

// Finish tira da fila: só muda o que está em 'requested'.
func (s *PostgresStore) Finish(ctx context.Context, applicationID int64, status, note string) (Submission, error) {
	return s.one(ctx, `UPDATE submissions SET status = $2, note = NULLIF($3, ''), updated_at = now()
		WHERE application_id = $1 AND status = 'requested' RETURNING `+cols, applicationID, status, note)
}
