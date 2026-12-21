# web

Frontend do MyJob Hub em React + TypeScript (Vite).

- **Quadro kanban:** uma coluna por fase. Arrastar um card muda a fase e grava o histórico.
- **Nova vaga:** formulário com empresa, cargo, link, local, modelo, faixa salarial, origem e anotações.
- **Detalhes:** painel lateral com os dados da vaga, mudança de fase com nota, histórico, edição e exclusão.
- Destaca vagas paradas há 14 dias ou mais e tem busca por empresa ou cargo.

```bash
npm install
npm run dev   # http://localhost:5173 (o Vite repassa /api para a API em :8080)
```

A API precisa estar rodando (`make run` na raiz do repositório).
