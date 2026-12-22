-- +goose Up

-- Currículos-base: a fonte de verdade que o agente lê para montar as versões por vaga.
CREATE TABLE resumes (
    id          BIGSERIAL PRIMARY KEY,
    title       TEXT        NOT NULL,
    track       TEXT        NOT NULL CHECK (track IN ('go', 'devops')),
    language    TEXT        NOT NULL CHECK (language IN ('pt', 'en')),
    content     TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Currículos por vaga: nascem como pedido (pending) e o agente os completa (ready).
CREATE TABLE tailored_resumes (
    id              BIGSERIAL PRIMARY KEY,
    application_id  BIGINT      NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    base_resume_id  BIGINT      REFERENCES resumes (id) ON DELETE SET NULL,
    track           TEXT        NOT NULL CHECK (track IN ('go', 'devops')),
    status          TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready')),
    job_description TEXT,
    content         TEXT,
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT ready_has_content CHECK (status = 'pending' OR content IS NOT NULL)
);

CREATE INDEX tailored_resumes_application_idx ON tailored_resumes (application_id, id DESC);

-- No máximo um pedido em aberto por vaga.
CREATE UNIQUE INDEX tailored_resumes_pending_idx ON tailored_resumes (application_id) WHERE status = 'pending';

-- +goose Down
DROP TABLE tailored_resumes;
DROP TABLE resumes;
