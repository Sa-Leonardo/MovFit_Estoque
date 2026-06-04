# MovFit Estoque

Sistema desktop offline para controle de estoque de academia, feito com Go, Wails, React, TailwindCSS e SQLite.

## Recursos

- Login local com senha criptografada (`admin` / `admin123` no primeiro acesso)
- Dashboard com indicadores, alertas de estoque baixo e gráfico de movimentações
- CRUD de produtos com busca, filtros, paginação e ordenação
- Entradas e saídas com bloqueio de estoque negativo
- Relatórios de estoque, movimentações e vendas
- Exportação CSV, Excel compatível e PDF simples
- Backup e restauração local do banco SQLite
- Configurações da academia, tema e backup automático

## Requisitos

- Go 1.23+
- Node.js 22+
- Wails CLI v2

## Executar em desenvolvimento

```powershell
cmd /c npm.cmd install --prefix frontend
go mod tidy
wails dev
```

## Gerar executável Windows

```powershell
cmd /c npm.cmd install --prefix frontend
cmd /c npm.cmd run build --prefix frontend
go build -tags production -ldflags "-H windowsgui" -o dist\academia-estoque.exe .
```

O executável será gerado em `dist\academia-estoque.exe`.

## Banco de dados

O banco SQLite é criado automaticamente em:

```text
%APPDATA%\MovFit Estoque\movfit_estoque.db
```

As tabelas e o usuário administrador padrão são criados no primeiro início do aplicativo.
