# 🏥 Hospital Teste — API de Cadastro de Pacientes

Aplicação web em Go que expõe um CRUD de pacientes sobre PostgreSQL, com interface
HTML servida pelo próprio servidor. Não há framework: apenas a biblioteca padrão
(`net/http`, `database/sql`, `html/template`) mais o driver `lib/pq` e o `godotenv`.

---

## 🛠️ Pré-requisitos

1. **Go 1.21 ou superior** (versão exigida no `go.mod`): [Download do Go](https://go.dev/dl/)
2. **PostgreSQL 16** — a forma mais simples é via **Docker Desktop**: [Download do Docker](https://www.docker.com/products/docker-desktop/)
   Se você já tem um PostgreSQL instalado localmente, o Docker é dispensável: basta
   apontar as variáveis do `.env` para a sua instância.
3. **Um cliente SQL** para criar a tabela — **DBeaver Community** ([download](https://dbeaver.io/download/)),
   `psql` ou qualquer outro de sua preferência.

---

## 🚀 Passo a Passo para Execução

### 1. Acessar a Pasta do Repositório

Abra o terminal na raiz do projeto (a pasta que contém o `go.mod`):

```bash
cd "API hospitalar"
```

### 2. Criar o Arquivo `.env`

O `.env` **não vem no repositório** — ele está listado no `.gitignore` por conter
credenciais. Crie o seu a partir do modelo versionado:

```bash
# PowerShell
Copy-Item .env.example .env

# bash
cp .env.example .env
```

Conteúdo padrão, já compatível com o `docker-compose.yml`:

```env
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=hospital_teste
DB_HOST=localhost
DB_PORT=5432
```

> Se alguma dessas variáveis estiver ausente ou vazia, o servidor **não sobe** e
> informa exatamente quais faltam. Isso é intencional: subir com configuração
> incompleta só adiaria o erro para a primeira operação do usuário.

Variáveis opcionais:

| Variável      | Padrão    | Efeito                                                        |
| ------------- | --------- | --------------------------------------------------------------- |
| `APP_PORT`    | `8080`    | Porta HTTP em que o servidor escuta (só o `app/main.go` local)  |
| `DB_SSLMODE`  | `disable` | Modo SSL da conexão com o Postgres. Bancos gerenciados (Neon, Supabase etc.) geralmente exigem `require` |

### 3. Iniciar o Banco de Dados com Docker

```bash
docker compose up -d
```

Sobe um container `hospital_teste_db` com PostgreSQL 16 na porta 5432, com volume
`pgdata` para persistir os dados entre reinícios. O parâmetro `-d` roda em segundo plano.

> O `docker-compose.yml` já está pronto no repositório; o `docker-compose.yml.example`
> é uma cópia idêntica, mantida apenas como modelo de entrega.

### 4. Criar a Tabela

O projeto **não aplica migrações automaticamente** — a tabela precisa ser criada
uma vez, à mão.

Pelo DBeaver:

1. **Nova Conexão** → **PostgreSQL**.
2. Preencha com os valores do `.env`: Host `localhost`, Port `5432`,
   Database `hospital_teste`, Username `postgres`, Password `postgres`.
3. **Testar Conexão** (autorize o download do driver, se pedido) e conclua.
4. Abra o console SQL: botão direito no banco `hospital_teste` → **Editor SQL** → **Novo Script SQL**.
5. Cole o script abaixo e execute com `Alt + X`.

Ou, direto pelo `psql` do container:

```bash
docker exec -i hospital_teste_db psql -U postgres -d hospital_teste
```

```sql
CREATE TABLE patients (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(150) NOT NULL,
    cpf VARCHAR(14) NOT NULL UNIQUE,
    birth_date DATE NOT NULL,
    phone VARCHAR(20),
    diagnosis TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### 5. Instalar Dependências e Executar o Servidor

```bash
go mod tidy
go run app/main.go
```

Mensagem de sucesso no console:

```text
2026/08/12 15:52:51 Servidor do Hospital Teste iniciado com sucesso em http://localhost:8080
```

Se o banco estiver fora do ar, o servidor encerra imediatamente com o motivo:

```text
Erro ao conectar ao banco de dados: banco de dados inacessível em localhost:5432: dial tcp ...
```

### 6. Acessar o Sistema pelo Navegador

👉 **[http://localhost:8080](http://localhost:8080)**

---

## ☁️ Deploy no Vercel

O `app/main.go` sobe um processo único e de longa duração — o oposto do modelo da
Vercel, que executa cada rota como uma função serverless isolada. Por isso o
deploy usa uma estrutura paralela em `api/`, que reaproveita os mesmos pacotes
`app/handlers` e `app/utils`; o `app/main.go` continua servindo só para rodar
localmente.

### 1. Banco de dados gerenciado

O Postgres do `docker-compose.yml` é só para desenvolvimento local. Em produção,
use um provedor com **pooler de conexões** (ex.: [Neon](https://neon.tech) ou
[Supabase](https://supabase.com)) — funções serverless abrem conexões de curta
duração e concorrentes, e um Postgres sem pooler estoura o limite de conexões
rapidamente. Depois de criar o banco, rode o `CREATE TABLE` do passo 4 acima
nele.

### 2. Variáveis de ambiente no projeto Vercel

No painel do projeto (**Settings → Environment Variables**), cadastre:

```text
DB_USER=...
DB_PASSWORD=...
DB_NAME=...
DB_HOST=...
DB_PORT=5432
DB_SSLMODE=require
```

O `.env` local não é lido em produção — essas variáveis substituem-no.

### 3. Deploy

Pela CLI, a partir da raiz do projeto:

```bash
npm install -g vercel
vercel
```

Ou conectando o repositório Git direto pelo painel da Vercel — o build do Go é
detectado automaticamente a partir da pasta `api/`, sem configuração adicional
além do `vercel.json` já versionado.

### O que muda em relação ao `app/main.go`

- **Rotas.** Cada arquivo em `api/<rota>/index.go` é uma função independente
  (`api/criar`, `api/buscar`, `api/atualizar`, `api/deletar`); o `vercel.json`
  reescreve `/criar`, `/buscar`, `/atualizar` e `/deletar` para elas, e `/` para
  `static/index.html`. Os arquivos estáticos em `static/` são servidos
  diretamente pela CDN da Vercel, sem passar pelo Go.
- **Conexão com o banco.** Não existe um `main` compartilhado para abrir o pool
  uma única vez. `utils.GetPooledDB()` abre a conexão na primeira invocação de
  cada função e a reaproveita enquanto a instância serverless estiver "quente" —
  mas cada função (e cada instância) tem seu próprio pool, daí a exigência do
  pooler no passo 1.
- **Timeouts e porta.** Os timeouts de `http.Server` e a variável `APP_PORT` do
  `main.go` não se aplicam; a Vercel controla o timeout de cada função (o plano
  contratado define o limite).

---

## 🔌 Rotas

| Método | Rota         | Parâmetros                                              | Resposta                                                        |
| ------ | ------------ | ------------------------------------------------------- | --------------------------------------------------------------- |
| `GET`  | `/`          | —                                                       | Página inicial                                                    |
| `POST` | `/criar`     | `full_name`, `cpf`, `birth_date`, `phone`, `diagnosis`  | `303` de volta ao formulário com `?status=&msg=`                  |
| `GET`  | `/buscar`    | `cpf` (query string)                                    | Página HTML com a ficha do paciente                               |
| `POST` | `/atualizar` | `cpf`, `full_name`, `phone`, `diagnosis`                | `303` de volta ao formulário com `?status=&msg=`                  |
| `POST` | `/deletar`   | `cpf`                                                   | `303` de volta ao formulário com `?status=&msg=`                  |

Detalhes de comportamento:

- Acessar `/criar`, `/atualizar` ou `/deletar` com `GET` apenas redireciona ao
  formulário correspondente — não executa nada.
- **`/atualizar` não altera `cpf` nem `birth_date`.** O CPF é a chave usada para
  localizar o registro e a data de nascimento é tratada como imutável. Para
  corrigir qualquer um dos dois, é preciso deletar e cadastrar novamente.
- As mensagens de retorno chegam ao formulário pela query string (`status=success`
  ou `status=error` e `msg=...`) e são exibidas pelo JavaScript de cada página.

### Validação de entrada

As restrições do HTML (`required`, `pattern`, `maxlength`) valem só no navegador —
uma requisição feita fora dele as ignora. Por isso **todo campo é revalidado no
servidor** antes de chegar ao banco:

| Campo        | Regra                                                                     |
| ------------ | ------------------------------------------------------------------------- |
| `cpf`        | Máscara descartada; exige exatamente 11 dígitos. Gravado e buscado sempre sem pontuação, então `123.456.789-01` e `12345678901` localizam o mesmo paciente. |
| `full_name`  | Obrigatório, no máximo 150 caracteres                                     |
| `birth_date` | Obrigatório, formato `AAAA-MM-DD`, data real, não futura e não anterior a 1900 |
| `phone`      | Opcional, no máximo 20 caracteres                                         |
| `diagnosis`  | Opcional, no máximo 2000 caracteres                                       |

---

## 📁 Estrutura de Pastas

```text
app/
  main.go                      # Abre o pool do banco, monta as rotas e sobe o servidor com timeouts (uso local)
  handlers/
    common.go                  # Redirecionamentos com status, detecção de CPF duplicado, máscara de CPF nos logs
    validation.go              # Validação server-side de todos os campos do formulário
    createPatientHandler.go    # POST /criar
    getPatientHandler.go       # GET /buscar + template HTML da ficha do paciente
    updatePatientHandler.go    # POST /atualizar
    deletePatientHandler.go    # POST /deletar
  utils/
    connectToDB.go             # Monta a DSN a partir do ambiente e abre o pool PostgreSQL
    pooledDB.go                # Pool reaproveitado entre invocações "quentes" de cada função na Vercel
    createPatient.go           # INSERT
    getPatient.go              # SELECT + struct Patient
    updatePatient.go           # UPDATE
    deletePatient.go           # DELETE
api/                           # Uma função serverless por rota, usada só no deploy na Vercel
  criar/index.go                # POST /criar
  buscar/index.go                # GET /buscar
  atualizar/index.go             # POST /atualizar
  deletar/index.go               # POST /deletar
vercel.json                    # Reescreve /criar, /buscar, /atualizar, /deletar e / para as funções e estáticos
static/
  index.html                   # Página inicial com os cards de atalho
  forms/
    createPatient.html         # Formulário de cadastro
    getPatient.html            # Formulário de pesquisa
    updatePatient.html         # Formulário de edição
    deletePatient.html         # Formulário de exclusão
  js/
    forms.js                   # Banner de status, máscaras de CPF/telefone e validação por campo
  styles/
    theme.css                  # Tokens de cor, reset e componentes compartilhados — carregado por todas as páginas
    index.style.css            # Só a home: cabeçalho, grade e cards
    createPatient.style.css    # Só a cor de destaque da tela
    getPatient.style.css       # Ficha de resultado do paciente
    updatePatient.style.css    # Só a cor de destaque da tela
    deletePatient.style.css    # Cor de destaque e tarja de aviso da exclusão
.env.example                   # Modelo das variáveis de ambiente
.env                           # Credenciais locais — criado por você, ignorado pelo Git
docker-compose.yml             # PostgreSQL 16 pronto para subir
docker-compose.yml.example     # Cópia do arquivo acima, mantida como modelo
go.mod                         # Módulo hospital-teste (Go 1.21) e dependências
go.sum                         # Checksums das dependências
README.md                      # Este guia
```

---

## ⚙️ Notas de Implementação

- **Pool único de conexões.** `utils.ConnectToDB()` é chamada uma só vez, no
  `main`, e o `*sql.DB` resultante é injetado em cada handler. `*sql.DB` já é um
  pool seguro para uso concorrente — abri-lo e fechá-lo por requisição custaria um
  handshake TCP a cada acesso e esgotaria as conexões do banco sob carga.
- **Escape de HTML.** A ficha do paciente é renderizada com `html/template`, que
  escapa cada campo conforme o contexto. Concatenar dados do banco direto na
  resposta permitiria que um paciente cadastrado com marcação no nome executasse
  script no navegador de quem o buscasse.
- **Consultas parametrizadas.** Todo SQL usa placeholders (`$1`, `$2`, …); nenhum
  valor de formulário é concatenado na query.
- **Mensagens de erro honestas.** "CPF já cadastrado" só aparece quando o
  PostgreSQL de fato reportou violação de `UNIQUE` (código `23505`), e "paciente
  não encontrado" só quando a consulta retornou zero linhas. Qualquer outra falha
  vira uma mensagem genérica na tela e o erro real no log do servidor.
- **Logs sem dado pessoal.** CPFs aparecem mascarados nos logs (`123*****901`).
- **Timeouts de HTTP.** O servidor define `ReadHeaderTimeout`, `ReadTimeout`,
  `WriteTimeout` e `IdleTimeout`, para que conexões lentas ou ociosas não fiquem
  seguradas indefinidamente.
- **DSN escapada.** A string de conexão é montada com `net/url`, então senhas com
  espaços ou caracteres especiais não a corrompem.

---

## ⚠️ Limitações Conhecidas

Este é um projeto acadêmico. Antes de qualquer uso real com dados de pacientes:

- **Sem autenticação e sem autorização.** Qualquer pessoa com acesso à porta pode
  ler, alterar e apagar todos os registros.
- **Sem proteção contra CSRF** nos formulários de `/atualizar` e `/deletar`.
- **`sslmode=disable` por padrão** — o tráfego até o banco não é criptografado a
  menos que `DB_SSLMODE` seja configurada (necessário em produção, ver
  [Deploy no Vercel](#☁️-deploy-no-vercel)).
- **CPF não é validado por dígito verificador**, apenas pela quantidade de dígitos.
  Isso é proposital, para não invalidar dados de teste como `12345678901`.
- **Sem script de migração versionado.** A tabela é criada manualmente pelo SQL
  desta página, e o `docker-compose.yml` não a cria sozinho nem define healthcheck.
- **Sem testes automatizados.**

---

## 🎨 Front-end

A interface é escura por padrão. Não há framework de CSS nem build: são folhas de
estilo escritas à mão e um arquivo de JavaScript sem dependências.

### Organização

`theme.css` concentra o reset, os tokens de cor e todo componente que aparece em
mais de uma tela — formulários, botões, alertas, foco de teclado. Cada página
carrega esse arquivo **antes** do seu próprio, e o arquivo da página traz apenas o
que é exclusivo dela. Antes disso, as mesmas regras estavam copiadas nos cinco CSS
e a cor primária aparecia escrita à mão em dezenas de lugares.

Toda cor vem de uma variável CSS declarada em `:root`. Para mudar a identidade
visual do sistema inteiro, basta editar o bloco de tokens no topo do `theme.css`.

### Paleta

| Token         | Valor     | Uso                        |
| ------------- | --------- | -------------------------- |
| `--bg`        | `#14161b` | Fundo da página            |
| `--surface`   | `#1b1e24` | Cards e formulários        |
| `--surface-2` | `#22262e` | Campos de entrada          |
| `--text`      | `#dde1e6` | Texto principal            |
| `--primary`   | `#6f9dd1` | Azul de destaque           |
| `--success`   | `#7fa88c` | Cadastro e confirmações    |
| `--warning`   | `#c4a373` | Atualização                |
| `--danger`    | `#c78383` | Exclusão e erros           |

As cores são dessaturadas de propósito. É um sistema de uso clínico, que fica
aberto o dia inteiro, então os tons se apoiam no cinza em vez de saturar — e o
fundo é cinza-azulado, não preto. Ainda assim, todas mantêm contraste acima de
4.5:1 sobre `--bg`, o mínimo da WCAG AA para texto normal.

**Uma cor por ação.** Cada tela define seu próprio `--accent`, e botão, anel de
foco e ícones acompanham. Assim a tela de exclusão é inteiramente vermelha e a de
cadastro, verde — a gravidade da operação fica visível antes de o usuário ler o
texto, em vez de quatro cards azuis idênticos na home.

### Comportamento dos formulários

Tudo isso vive em `static/js/forms.js`, compartilhado pelas quatro telas:

- **Banner de status** lido da query string após cada operação. A URL é limpa em
  seguida, para que um F5 não repita o aviso de uma operação já concluída.
- **Máscara de CPF e telefone** durante a digitação. O CPF é enviado com pontuação
  e o servidor a descarta antes de gravar ou consultar.
- **Erro por campo**, exibido abaixo do input ao sair dele, com o mesmo texto que o
  servidor devolveria. É conveniência: quem envia a requisição fora do navegador
  ignora esse arquivo, e por isso [o servidor revalida tudo](#validação-de-entrada).

### Acessibilidade e resiliência

- **Foco de teclado visível** via `:focus-visible` — aparece na navegação por `Tab`
  sem poluir o clique de mouse.
- **`prefers-reduced-motion`** desliga as transições para quem configurou isso no
  sistema.
- **Conteúdo alinhado ao topo.** O layout anterior centralizava verticalmente, o
  que cortava o topo do formulário de cadastro em telas baixas, sem rolagem possível.
- **Fonte com fallback.** A Inter vem do Google Fonts; sem internet o navegador cai
  para a fonte do sistema, com métricas próximas o bastante para não deslocar o layout.
- **Ficha de resultado em grade**, com rótulo acima do valor. O layout anterior
  espremia o valor numa coluna de 60% da largura, quebrando nomes e diagnósticos longos.
