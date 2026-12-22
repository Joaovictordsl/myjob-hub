-- +goose Up
ALTER TABLE applications ADD COLUMN description TEXT;

-- O envio da candidatura: as perguntas do formulário, as respostas e o andamento.
CREATE TABLE submissions (
    application_id      BIGINT PRIMARY KEY REFERENCES applications (id) ON DELETE CASCADE,
    tailored_resume_id  BIGINT      REFERENCES tailored_resumes (id) ON DELETE SET NULL,
    status              TEXT        NOT NULL DEFAULT 'draft'
                        CHECK (status IN ('draft', 'requested', 'needs_input', 'submitted')),
    questions           JSONB       NOT NULL DEFAULT '[]',
    note                TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE submissions;
ALTER TABLE applications DROP COLUMN description;
