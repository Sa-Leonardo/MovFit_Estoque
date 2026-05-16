package database

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const DBPath = "database/academia_estoque.db"

func Connect() (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(DBPath), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", DBPath+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	db.SetMaxOpenConns(1)
	return db, nil
}

func Migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS produtos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nome TEXT NOT NULL,
			categoria TEXT NOT NULL DEFAULT '',
			quantidade INTEGER NOT NULL DEFAULT 0 CHECK (quantidade >= 0),
			preco REAL NOT NULL DEFAULT 0 CHECK (preco >= 0),
			fornecedor TEXT NOT NULL DEFAULT '',
			codigo TEXT NOT NULL DEFAULT '',
			criado_em DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_produtos_codigo ON produtos(codigo) WHERE codigo <> '';`,
		`CREATE INDEX IF NOT EXISTS idx_produtos_busca ON produtos(nome, categoria, fornecedor, codigo);`,
		`CREATE TABLE IF NOT EXISTS movimentacoes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			produto_id INTEGER NOT NULL,
			tipo TEXT NOT NULL CHECK (tipo IN ('entrada', 'saida')),
			quantidade INTEGER NOT NULL CHECK (quantidade > 0),
			observacao TEXT NOT NULL DEFAULT '',
			data DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (produto_id) REFERENCES produtos(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_movimentacoes_data ON movimentacoes(data DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_movimentacoes_produto ON movimentacoes(produto_id);`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}

	return nil
}

func Backup(db *sql.DB) error {
	if err := os.MkdirAll("database/backups", 0755); err != nil {
		return err
	}

	source, err := os.Open(DBPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer source.Close()

	name := fmt.Sprintf("academia_estoque_%s.db", time.Now().Format("20060102_150405"))
	target, err := os.Create(filepath.Join("database", "backups", name))
	if err != nil {
		return err
	}
	defer target.Close()

	_, err = io.Copy(target, source)
	return err
}
