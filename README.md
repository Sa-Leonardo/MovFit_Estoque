# Academia Estoque

Sistema local de controle de estoque para academia, feito com Go, Gin, SQLite, HTML, CSS, JavaScript puro e Bootstrap 5.

## O que o sistema faz

- Cadastro, edicao, exclusao, listagem e busca de produtos.
- Entrada e saida de estoque com historico.
- Dashboard com total de produtos, estoque baixo, valor total em estoque e movimentacoes recentes.
- Banco SQLite local em `database/academia_estoque.db`.
- Backup manual e backup automatico ao iniciar.
- Exportacao CSV dos produtos.
- Interface responsiva com layout administrativo.
- Bootstrap 5 e Bootstrap Icons servidos localmente pela pasta `assets/vendor`.

## Estrutura

```text
.
├── backend/
│   ├── database/      # conexao SQLite, migrations e backup
│   ├── handlers/      # controllers REST
│   ├── models/        # structs de dominio
│   └── routes/        # rotas Gin
├── frontend/          # paginas HTML
├── assets/            # CSS e JavaScript
├── database/          # banco SQLite e backups locais
├── scripts/           # scripts de build
├── main.go
└── go.mod
```

## Como executar

1. Instale o Go.
2. Abra o terminal na pasta do projeto.
3. Rode:

```powershell
go mod tidy
go run main.go
```

4. Abra no navegador:

```text
http://localhost:8080
```

## Paginas

- Dashboard: `http://localhost:8080`
- Produtos: `http://localhost:8080/app/produtos`
- Movimentacoes: `http://localhost:8080/app/movimentacoes`

## API

As rotas principais existem em `/api` e tambem no formato REST solicitado:

```text
GET    /api/produtos
POST   /api/produtos
PUT    /api/produtos/:id
DELETE /api/produtos/:id

POST   /api/movimentacoes
GET    /api/movimentacoes

GET    /api/dashboard
POST   /api/backup
GET    /api/produtos/exportar
```

Aliases REST solicitados:

```text
GET    /produtos
POST   /produtos
PUT    /produtos/:id
DELETE /produtos/:id

POST   /movimentacoes
GET    /movimentacoes

GET    /dashboard
```

## Build para Windows

Rode:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\build-windows.ps1
```

O executavel sera criado em:

```text
dist\academia-estoque.exe
```

Mantenha as pastas `frontend`, `assets` e `database` ao lado do executavel.

O projeto usa um driver SQLite puro Go, entao nao precisa instalar GCC, Docker, PostgreSQL ou qualquer servico externo.

## Observacoes

- O banco e criado automaticamente se nao existir.
- As migrations rodam automaticamente ao iniciar.
- Produtos com quantidade menor ou igual a 5 aparecem como estoque baixo.
- Saidas de estoque sao bloqueadas quando a quantidade solicitada e maior que o estoque atual.
