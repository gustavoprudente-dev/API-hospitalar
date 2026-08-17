# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## O que é este projeto

API web em Go (módulo `hospital-teste`, Go 1.21) que expõe um CRUD de pacientes
sobre PostgreSQL, com a interface servida como HTML estático pelo próprio
servidor. Sem framework: apenas `net/http`, `database/sql`, `html/template`,
mais os pacotes `github.com/lib/pq` (driver Postgres) e `github.com/joho/godotenv`.
Projeto acadêmico — sem autenticação, autorização ou proteção CSRF (ver
"Limitações Conhecidas" no README.md).

## Comandos

Não há testes, linter ou Makefile configurados neste repositório.

```bash
# Banco de dados (Postgres 16 via Docker, porta 5432)
docker compose up -d

# Instalar dependências
go mod tidy

# Rodar o servidor (lê .env; falha imediatamente se faltar variável obrigatória)
go run app/main.go

# Compilar
go build ./...

# Vet (não há testes automatizados a rodar)
go vet ./...
```

O `.env` não é versionado; copie `.env.example` para `.env` antes de rodar. A
tabela `patients` não é criada por migração — precisa ser criada manualmente no
Postgres (script SQL no README.md).

## Arquitetura

**Fluxo de uma requisição de escrita** (`/criar`, `/atualizar`, `/deletar`):
handler em `app/handlers/` → valida cada campo do form via funções em
`app/handlers/validation.go` → chama a função correspondente em `app/utils/`
que executa o SQL parametrizado → handler redireciona (303) de volta ao form
de origem com status via `redirectWithStatus` (`app/handlers/common.go`),
carregando `?status=success|error&msg=...` na query string.

- **Pool de conexão único**: `utils.ConnectToDB()` (`app/utils/connectToDB.go`)
  é chamado uma única vez em `app/main.go`; o `*sql.DB` resultante é injetado
  em cada handler como parâmetro. Nunca abrir/fechar conexão por requisição.
- **CPF é a chave de busca**: sempre normalizado para 11 dígitos sem pontuação
  antes de gravar ou consultar (`normalizeCPF` em `validation.go`), para que
  `123.456.789-01` e `12345678901` localizem o mesmo registro. A formatação
  com pontuação (`formatCPF`) só existe para exibição.
- **`/atualizar` não altera `cpf` nem `birth_date`** — CPF é a chave de busca e
  a data de nascimento é tratada como imutável; corrigir qualquer um dos dois
  exige deletar e recadastrar.
- **Toda validação é revalidada no servidor** (`app/handlers/validation.go`),
  já que as restrições HTML (`required`, `pattern`, `maxlength`) só valem no
  navegador. Os limites espelham o schema da tabela `patients`.
- **Erros de negócio vs. erros internos**: `isUniqueViolation` (`common.go`)
  distingue violação de `UNIQUE` do Postgres (código `23505`, CPF duplicado)
  de qualquer outra falha, que vira mensagem genérica (`internalErrorMsg`) na
  tela enquanto o detalhe real vai para o log.
- **Ficha do paciente é renderizada com `html/template`** (não concatenação de
  string) para escapar cada campo por contexto e evitar XSS via dados
  cadastrados no banco.
- **Logs nunca expõem CPF completo** — sempre mascarado via `maskCPF`
  (`123*****901`).

## Estrutura

```text
app/
  main.go              # Abre o pool do banco, monta rotas no mux, sobe o servidor com timeouts
  handlers/
    common.go           # redirectWithStatus, isUniqueViolation, maskCPF/formatCPF
    validation.go        # Validação server-side de todos os campos
    createPatientHandler.go / getPatientHandler.go / updatePatientHandler.go / deletePatientHandler.go
  utils/
    connectToDB.go       # Monta a DSN via net/url a partir do .env e abre o pool
    createPatient.go / getPatient.go / updatePatient.go / deletePatient.go  # Um arquivo por operação SQL
static/                 # HTML/CSS/JS servidos como arquivos estáticos, sem build
  index.html, forms/*.html, js/forms.js, styles/theme.css (tokens compartilhados) + estilo por página
```

## Front-end

Sem framework de CSS nem build. `static/styles/theme.css` concentra reset,
tokens de cor (`--bg`, `--surface`, `--primary`, etc.) e componentes
compartilhados entre as quatro telas; cada página carrega esse arquivo antes
do seu próprio CSS, que traz só o que é exclusivo dela. Cada tela define seu
próprio `--accent` (cadastro = verde, exclusão = vermelho, etc.) para que a
gravidade da operação seja visível antes de ler o texto. `static/js/forms.js`
é compartilhado pelas quatro telas: lê o banner de status da query string,
aplica máscara de CPF/telefone durante a digitação, e mostra erro por campo —
sempre como conveniência de UX, nunca como substituto da validação do servidor.
