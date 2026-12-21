-- +goose Up
CREATE TABLE companies (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    website     TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Nomes de empresa são únicos sem diferenciar maiúsculas/minúsculas.
CREATE UNIQUE INDEX companies_name_lower_idx ON companies (lower(name));

CREATE TYPE application_status AS ENUM (
    'interest',
    'applied',
    'screening',
    'interview',
    'technical_test',
    'offer',
    'rejected',
    'withdrawn'
);

CREATE TYPE work_model AS ENUM ('remote', 'hybrid', 'onsite');

CREATE TABLE applications (
    id          BIGSERIAL PRIMARY KEY,
    company_id  BIGINT             NOT NULL REFERENCES companies (id),
    role        TEXT               NOT NULL,
    job_url     TEXT,
    location    TEXT,
    work_model  work_model,
    salary_min  INTEGER,
    salary_max  INTEGER,
    currency    CHAR(3),
    source      TEXT,
    notes       TEXT,
    status      application_status NOT NULL DEFAULT 'interest',
    applied_at  DATE,
    created_at  TIMESTAMPTZ        NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ        NOT NULL DEFAULT now(),
    CONSTRAINT salary_range CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_min <= salary_max)
);

CREATE INDEX applications_status_idx ON applications (status);
CREATE INDEX applications_company_idx ON applications (company_id);

CREATE TABLE status_history (
    id              BIGSERIAL PRIMARY KEY,
    application_id  BIGINT             NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    from_status     application_status,
    to_status       application_status NOT NULL,
    note            TEXT,
    changed_at      TIMESTAMPTZ        NOT NULL DEFAULT now()
);

CREATE INDEX status_history_application_idx ON status_history (application_id, changed_at);

-- +goose Down
DROP TABLE status_history;
DROP TABLE applications;
DROP TYPE work_model;
DROP TYPE application_status;
DROP TABLE companies;
