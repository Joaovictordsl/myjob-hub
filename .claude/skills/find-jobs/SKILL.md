---
name: find-jobs
description: Busca vagas na NaGringa que combinam com o usuário, cadastra no MyJob Hub, monta o currículo de cada uma e prepara a candidatura. Use quando o usuário pedir para achar vagas novas, preencher a aba Candidatar ou se candidatar pela NaGringa.
---

# Buscar vagas e preparar candidaturas

Argumento opcional: tema ou quantidade. Ex.: `/find-jobs devops 5`. Padrão: até 3 vagas.

Precisa dos servidores MCP `myjob-hub` e NaGringa.

## Passos

1. Chame `match_jobs` na NaGringa; se vier pouco, complete com `search_jobs` (Go, DevOps, SRE).
   Veja `list_applications` nos dois servidores e pule vagas repetidas ou já candidatadas.
2. Abra cada vaga com `get_job` e depois a página oficial (`applyUrl`). Descarte as encerradas,
   as exclusivas para um grupo do qual o usuário não disse fazer parte e as que exigem algo
   eliminatório que ele não tem. Se pedir mais anos do que ele tem, só entre como aposta, avisando.
3. Cadastre com `create_application` na fase `interest`: empresa, cargo, link oficial sem rastreio,
   local, modelo, salário se publicado, `source: NaGringa` e o texto completo da vaga em `description`
   (Markdown simples: `## ` nos títulos, `- ` nas listas), copiado da página oficial, sem resumir.
4. Monte o currículo e o `fit` seguindo a skill `tailor-resume` e grave com `save_tailored_resume`.
   Toda vaga adicionada precisa ter os dois.
5. Grave as perguntas do formulário com `save_application_form`, sem nome, contato, LinkedIn e currículo.
   No Greenhouse elas vêm em `boards-api.greenhouse.io/v1/boards/<empresa>/jobs/<id>?questions=true`.
   Marque `sensitive` em CPF, documentos, gênero, orientação, raça, deficiência, saúde, parentesco e
   salário. Só sugira `answer` se um currículo-base ou `list_submissions` comprovar.
6. Mostre a lista: porcentagem de fit, pontos fracos, dados que faltam no formulário e o link do hub.

## Enviar a candidatura

Esta skill não envia nada. O usuário revisa a vaga em `/candidatar`, clica em **Me candidatar** e
aprova; a skill `apply-job` faz o envio.
