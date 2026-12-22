-- +goose Up
-- Comparação do currículo com os requisitos da vaga. A porcentagem é calculada, não gravada.
ALTER TABLE tailored_resumes ADD COLUMN fit JSONB;

-- +goose Down
ALTER TABLE tailored_resumes DROP COLUMN fit;
