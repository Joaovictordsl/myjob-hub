# MyJob Hub

Hub pessoal para acompanhar candidaturas a vagas: onde me candidatei, em que
fase está cada processo, o que aguarda resposta e como cada vaga evoluiu ao
longo do tempo.

**Stack:** Go (API REST, `net/http` da biblioteca padrão) · PostgreSQL · React +
TypeScript (Vite) · IA com MCP e RAG (roadmap)

## Arquitetura

Monólito modular num único repositório. Cada módulo de domínio é dono das
suas tabelas e expõe um `Service`. Um módulo nunca lê a tabela de outro: quando
`applications` precisa de dados de empresa, chama o `Service` de `companies`.
Isso mantém as fronteiras claras e permite separar um módulo no futuro.

```
myjob-hub/
├── backend/
│   ├── cmd/api/              # main: configuração, montagem dos módulos, servidor HTTP
│   ├── internal/
│   │   ├── applications/     # candidaturas e histórico de fases (handler, service, store)
│   │   ├── companies/        # empresas
│   │   ├── status/           # as fases do funil (sem banco, vocabulário compartilhado)
│   │   └── platform/         # config, banco + migrations, utilidades HTTP
│   └── migrations/           # SQL versionado (goose), embutido no binário
├── web/                      # frontend React + TypeScript (kanban)
├── docker-compose.yml        # Postgres local
└── Makefile
```

### Modelo de dados

- `companies`: empresas, com nome único sem diferenciar maiúsculas.
- `applications`: a candidatura (cargo, link, local, modelo de trabalho,
  faixa salarial, origem, anotações, fase atual, data de candidatura).
- `status_history`: cada mudança de fase, com a fase anterior, a nova, uma
  nota opcional e a data. A mudança e o registro no histórico acontecem na
  mesma transação.

### Fases

| valor            | fase          |
|------------------|---------------|
| `interest`       | Interesse     |
| `applied`        | Candidatado   |
| `screening`      | Triagem       |
| `interview`      | Entrevista    |
| `technical_test` | Teste técnico |
| `offer`          | Oferta        |
| `rejected`       | Rejeitado     |
| `withdrawn`      | Desistiu      |

Ao sair de `interest` sem data de candidatura, a API preenche `applied_at`
com a data do dia.

## Rodando localmente

Requisitos: Go 1.24+, Node 20+ e Docker (ou um Postgres local com o usuário `myjob`).

```bash
make db-up   # sobe o Postgres (cria também o banco myjob_test)
make run     # aplica as migrations e sobe a API em :8080
make web     # em outro terminal: sobe o frontend em http://localhost:5173
make test    # testes de unidade e de integração
```

As variáveis de ambiente estão em [.env.example](.env.example).

## API

| método | rota                              | descrição                                   |
|--------|-----------------------------------|---------------------------------------------|
| GET    | `/healthz`                        | saúde da API e do banco                     |
| GET    | `/api/statuses`                   | fases na ordem do funil (colunas do kanban) |
| GET    | `/api/applications`               | lista; filtros `status`, `company_id`, `q`  |
| POST   | `/api/applications`               | cria uma candidatura                        |
| GET    | `/api/applications/{id}`          | detalhes                                    |
| PATCH  | `/api/applications/{id}`          | edita só os campos enviados                 |
| DELETE | `/api/applications/{id}`          | remove                                      |
| POST   | `/api/applications/{id}/status`   | muda a fase e grava o histórico             |
| GET    | `/api/applications/{id}/history`  | histórico de fases                          |
| GET    | `/api/companies`                  | empresas cadastradas                        |

Exemplo:

```bash
curl -X POST localhost:8080/api/applications \
  -H 'Content-Type: application/json' \
  -d '{"company":"Acme","role":"Backend Engineer (Go)","work_model":"remote",
       "salary_min":12000,"salary_max":16000,"currency":"BRL",
       "job_url":"https://acme.dev/jobs/42","source":"LinkedIn"}'

curl -X POST localhost:8080/api/applications/1/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"interview","note":"Entrevista com a tech lead na quinta"}'
```

## Roadmap

- [x] **1. Base:** monorepo, Postgres, migrations, módulo de candidaturas com histórico de fases, testes e CI
- [ ] **2. API completa:** resumo por fase, vagas paradas há mais de X dias, paginação
- [x] **3. Interface:** kanban em React + TypeScript e tela de detalhes
- [ ] **4. IA e deploy:** servidor MCP expondo a API como ferramentas para agentes; RAG com
      embeddings no pgvector (descrições de vaga, anotações e CV); deploy
