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
│   ├── cmd/mcp/              # servidor MCP (stdio) para agentes
│   ├── internal/
│   │   ├── applications/     # candidaturas e histórico de fases (handler, service, store)
│   │   ├── companies/        # empresas
│   │   ├── mcpserver/        # ferramentas MCP sobre os Services de candidaturas e currículos
│   │   ├── resumes/          # currículos-base e versões adaptadas por vaga
│   │   ├── submissions/      # envio das candidaturas: perguntas, aprovação e andamento
│   │   ├── status/           # as fases do funil (sem banco, vocabulário compartilhado)
│   │   └── platform/         # config, banco + migrations, utilidades HTTP
│   └── migrations/           # SQL versionado (goose), embutido no binário
├── web/                      # frontend React + TypeScript (kanban e página de candidatura)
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
- `resumes`: os currículos-base em Markdown, por trilha (Go ou DevOps) e idioma.
- `tailored_resumes`: o currículo de cada vaga. Nasce como pedido (`pending`) e
  fica `ready` quando o agente grava o texto. Há no máximo um pedido em aberto por vaga.
  Guarda também a comparação com a vaga (`fit`): cada requisito bate, falta ou não bate. A
  porcentagem é calculada pelo hub: obrigatório pesa 2, desejável pesa 1, e "falta" vale metade.
- `submissions`: as perguntas do formulário de cada vaga, as respostas e o andamento
  (`draft`, `requested`, `needs_input`, `submitted`). Dados sensíveis nunca são guardados.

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

Requisitos: Go 1.25+, Node 20+ e Docker (ou um Postgres local com o usuário `myjob`).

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
| GET, POST   | `/api/resumes`               | lista (filtro `track`) e cria currículos-base |
| PUT, DELETE | `/api/resumes/{id}`          | substitui ou remove um currículo-base       |
| POST   | `/api/applications/{id}/tailored-resumes` | pede ao agente um currículo para a vaga |
| GET    | `/api/tailored-resumes`           | pedidos e currículos prontos                |
| PATCH, DELETE | `/api/tailored-resumes/{id}` | edita o texto ou remove                   |
| GET    | `/api/submissions`                | formulários e andamento dos envios          |
| POST, DELETE | `/api/applications/{id}/submission` | aprova o envio ou tira da fila      |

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

## Servidor MCP

O `cmd/mcp` expõe as candidaturas e os currículos para agentes de IA. Ele usa o mesmo `Service`
da API, com as mesmas validações e o mesmo histórico, e fala direto com o
banco: a API não precisa estar no ar.

| ferramenta           | o que faz                                              |
|----------------------|--------------------------------------------------------|
| `list_applications`  | lista, com filtros por fase, empresa e cargo           |
| `get_application`    | detalhes e histórico de uma candidatura                |
| `create_application` | cadastra                                               |
| `update_application` | edita só os campos enviados                            |
| `change_status`      | muda a fase e grava o motivo no histórico              |
| `list_resumes`       | currículos-base completos, com filtro por trilha       |
| `list_resume_requests` | pedidos de currículo em aberto, com a vaga           |
| `save_tailored_resume` | grava o currículo e o fit da vaga e conclui o pedido |
| `save_application_form` | grava as perguntas do formulário para revisão       |
| `list_submissions`   | formulários de todas as vagas, com as respostas        |
| `list_submission_requests` | candidaturas aprovadas para envio                |
| `report_submission`  | registra o resultado; enviada, a vaga vai para Candidatado |

Excluir e editar currículos-base não estão disponíveis para agentes, de propósito.

O [.mcp.json](.mcp.json) registra o servidor no Claude Code: abra o `claude` na
raiz do projeto, aprove o servidor `myjob-hub` e confira com `/mcp`.

## Currículo por vaga

1. Em `/candidatar`, escolha a vaga e a trilha (Go ou DevOps) e faça o pedido.
2. No Claude Code, rode `/tailor-resume`. O agente lê o pedido, a vaga e os
   currículos-base pelo MCP e grava a versão adaptada, só com fatos que estão nas bases.
3. A página mostra o resultado sozinha. Revise, edite se precisar e baixe o PDF.

Os currículos ficam só no banco local, nunca no repositório.

## Candidatura pelo agente

1. `/find-jobs` busca vagas, grava a descrição, as perguntas do formulário e o currículo.
2. Em `/candidatar`, revise e clique em **Me candidatar**. O clique aprova aquela vaga, com
   aquele currículo e aquelas respostas.
3. `/apply-job`, no Claude Code aberto com `claude --chrome`, preenche o formulário, anexa o PDF
   e envia. CPF, dados de diversidade, CAPTCHA e login ficam com você.

O agente recebe os currículos-base inteiros, sem busca vetorial: são poucos e cabem no
contexto. O pgvector passa a valer a pena com um volume maior de textos.

## Roadmap

- [x] **1. Base:** monorepo, Postgres, migrations, módulo de candidaturas com histórico de fases, testes e CI
- [ ] **2. API completa:** resumo por fase, vagas paradas há mais de X dias, paginação
- [x] **3. Interface:** kanban em React + TypeScript e tela de detalhes
- [ ] **4. IA e deploy:** ~~servidor MCP expondo as candidaturas para agentes~~ (feito); RAG com
      embeddings no pgvector (descrições de vaga, anotações e CV); deploy
