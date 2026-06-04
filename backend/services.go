package backend

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type MovementService struct {
	db        *sql.DB
	products  *ProductRepository
	movements *MovementRepository
}

func NewMovementService(db *sql.DB, products *ProductRepository, movements *MovementRepository) *MovementService {
	return &MovementService{db: db, products: products, movements: movements}
}

func (s *MovementService) Create(m Movement) (Movement, error) {
	if m.Type != "entrada" && m.Type != "saida" {
		return Movement{}, errors.New("tipo de movimentacao invalido")
	}
	if err := requirePositive(m.Quantity, "quantidade deve ser maior que zero"); err != nil {
		return Movement{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Movement{}, err
	}
	defer tx.Rollback()
	var current int64
	var costPrice, salePrice float64
	if err := tx.QueryRow(`SELECT quantity, cost_price, sale_price FROM products WHERE id=?`, m.ProductID).Scan(&current, &costPrice, &salePrice); err != nil {
		return Movement{}, err
	}
	unitPrice := salePrice
	if m.Type == "entrada" {
		unitPrice = costPrice
	}
	next := current + m.Quantity
	if m.Type == "saida" {
		next = current - m.Quantity
	}
	if next < 0 {
		return Movement{}, errors.New("estoque insuficiente para esta saida")
	}
	if _, err := tx.Exec(`UPDATE products SET quantity=?, updated_at=datetime('now','localtime') WHERE id=?`, next, m.ProductID); err != nil {
		return Movement{}, err
	}
	res, err := tx.Exec(`INSERT INTO movements (product_id, type, quantity, observation, responsible, unit_price) VALUES (?, ?, ?, ?, ?, ?)`,
		m.ProductID, m.Type, m.Quantity, strings.TrimSpace(m.Observation), strings.TrimSpace(m.Responsible), unitPrice)
	if err != nil {
		return Movement{}, err
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return Movement{}, err
	}
	for _, item := range mustList(s.movements.List()) {
		if item.ID == id {
			return item, nil
		}
	}
	m.ID = id
	return m, nil
}

func mustList(items []Movement, err error) []Movement {
	if err != nil {
		return nil
	}
	return items
}

type DashboardService struct {
	products  *ProductRepository
	movements *MovementRepository
}

func NewDashboardService(products *ProductRepository, movements *MovementRepository) *DashboardService {
	return &DashboardService{products: products, movements: movements}
}

func (s *DashboardService) GetDashboard() (Dashboard, error) {
	db := s.products.db
	d := Dashboard{
		TopSellers: []TopSeller{},
		Chart:      []MovementSummary{},
		LowStock:   []Product{},
	}
	if err := db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN quantity <= min_stock THEN 1 ELSE 0 END),0),
			COALESCE(SUM(quantity * sale_price),0)
		FROM products`).Scan(&d.TotalProducts, &d.LowStockCount, &d.StockValue); err != nil {
		return d, err
	}
	if err := db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN type='entrada' THEN quantity * unit_price ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN type='saida' THEN quantity * unit_price ELSE 0 END),0)
		FROM movements
		WHERE strftime('%Y-%m', created_at)=strftime('%Y-%m','now','localtime')`).Scan(&d.MonthlyEntries, &d.MonthlyOutputs); err != nil {
		return d, err
	}
	rows, err := db.Query(`SELECT p.id, p.name, SUM(m.quantity) qty FROM movements m JOIN products p ON p.id=m.product_id WHERE m.type='saida' GROUP BY p.id, p.name ORDER BY qty DESC LIMIT 5`)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var t TopSeller
		if err := rows.Scan(&t.ProductID, &t.ProductName, &t.Quantity); err != nil {
			rows.Close()
			return d, err
		}
		d.TopSellers = append(d.TopSellers, t)
	}
	rows.Close()
	rows, err = db.Query(`WITH RECURSIVE days(day) AS (
			SELECT date('now','localtime','-6 day') UNION ALL SELECT date(day,'+1 day') FROM days WHERE day < date('now','localtime')
		)
		SELECT days.day,
			COALESCE(SUM(CASE WHEN m.type='entrada' THEN m.quantity * m.unit_price ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN m.type='saida' THEN m.quantity * m.unit_price ELSE 0 END),0)
		FROM days LEFT JOIN movements m ON date(m.created_at)=days.day GROUP BY days.day ORDER BY days.day`)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var c MovementSummary
		if err := rows.Scan(&c.Day, &c.Entries, &c.Outputs); err != nil {
			rows.Close()
			return d, err
		}
		d.Chart = append(d.Chart, c)
	}
	rows.Close()
	d.LowStock, err = s.products.LowStock(6)
	return d, err
}

type ReportService struct {
	db  *sql.DB
	ctx context.Context
}

func NewReportService(db *sql.DB, ctx context.Context) *ReportService {
	return &ReportService{db: db, ctx: ctx}
}

func (s *ReportService) Export(filters ReportFilters) (string, error) {
	dir, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: "Escolha a pasta para salvar o relatorio"})
	if err != nil || dir == "" {
		return "", errors.New("exportacao cancelada")
	}
	format := strings.ToLower(filters.Format)
	if format == "" {
		format = "csv"
	}
	name := fmt.Sprintf("relatorio_%s_%s.%s", filters.Type, time.Now().Format("20060102_150405"), mapExt(format))
	path := filepath.Join(dir, name)
	switch format {
	case "pdf":
		return path, s.writeTextPDF(path, filters)
	case "excel", "xlsx":
		return path, s.writeExcelCompat(path, filters)
	default:
		return path, s.writeCSV(path, filters)
	}
}

func mapExt(format string) string {
	if format == "excel" || format == "xlsx" {
		return "xls"
	}
	return format
}

func (s *ReportService) reportRows(filters ReportFilters) ([][]string, error) {
	switch filters.Type {
	case "movimentacoes", "vendas":
		where := `WHERE 1=1`
		args := []interface{}{}
		if filters.Type == "vendas" {
			where += ` AND m.type='saida'`
		}
		if filters.FromDate != "" {
			where += ` AND date(m.created_at) >= date(?)`
			args = append(args, filters.FromDate)
		}
		if filters.ToDate != "" {
			where += ` AND date(m.created_at) <= date(?)`
			args = append(args, filters.ToDate)
		}
		rows, err := s.db.Query(`SELECT m.created_at, p.name, m.type, m.quantity, m.unit_price, m.responsible, m.observation FROM movements m JOIN products p ON p.id=m.product_id `+where+` ORDER BY m.created_at DESC`, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := [][]string{{"Data", "Produto", "Tipo", "Quantidade", "Valor unitario", "Responsavel", "Observacao"}}
		for rows.Next() {
			var data, produto, tipo, resp, obs string
			var qtd int64
			var valor float64
			if err := rows.Scan(&data, &produto, &tipo, &qtd, &valor, &resp, &obs); err != nil {
				return nil, err
			}
			out = append(out, []string{data, produto, tipo, fmt.Sprint(qtd), fmt.Sprintf("%.2f", valor), resp, obs})
		}
		return out, rows.Err()
	default:
		rows, err := s.db.Query(`SELECT name, category, barcode, quantity, min_stock, cost_price, sale_price, supplier FROM products ORDER BY name`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := [][]string{{"Produto", "Categoria", "Codigo", "Quantidade", "Estoque minimo", "Custo", "Venda", "Fornecedor"}}
		for rows.Next() {
			var nome, cat, cod, forn string
			var qtd, min int64
			var custo, venda float64
			if err := rows.Scan(&nome, &cat, &cod, &qtd, &min, &custo, &venda, &forn); err != nil {
				return nil, err
			}
			out = append(out, []string{nome, cat, cod, fmt.Sprint(qtd), fmt.Sprint(min), fmt.Sprintf("%.2f", custo), fmt.Sprintf("%.2f", venda), forn})
		}
		return out, rows.Err()
	}
}

func (s *ReportService) writeCSV(path string, filters ReportFilters) error {
	rows, err := s.reportRows(filters)
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()
	return writer.WriteAll(rows)
}

func (s *ReportService) writeExcelCompat(path string, filters ReportFilters) error {
	rows, err := s.reportRows(filters)
	if err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = io.WriteString(file, "<html><meta charset=\"utf-8\"><table>")
	for _, row := range rows {
		_, _ = io.WriteString(file, "<tr>")
		for _, cell := range row {
			_, _ = io.WriteString(file, "<td>"+escapeHTML(cell)+"</td>")
		}
		_, _ = io.WriteString(file, "</tr>")
	}
	_, _ = io.WriteString(file, "</table></html>")
	return nil
}

func (s *ReportService) writeTextPDF(path string, filters ReportFilters) error {
	rows, err := s.reportRows(filters)
	if err != nil {
		return err
	}
	content := "MovFit Estoque - Relatorio\n\n"
	for _, row := range rows {
		content += strings.Join(row, " | ") + "\n"
	}
	// PDF minimo com texto compactado; suficiente para abrir em leitores comuns.
	stream := strings.ReplaceAll(content, "\\", "\\\\")
	stream = strings.ReplaceAll(stream, "(", "\\(")
	stream = strings.ReplaceAll(stream, ")", "\\)")
	pdf := fmt.Sprintf("%%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Count 1/Kids[3 0 R]>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj\n4 0 obj<</Length %d>>stream\nBT /F1 9 Tf 40 800 Td (%s) Tj ET\nendstream endobj\n5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj\ntrailer<</Root 1 0 R>>\n%%%%EOF", len(stream)+40, stream[:min(len(stream), 3500)])
	return os.WriteFile(path, []byte(pdf), 0644)
}

func escapeHTML(value string) string {
	value = strings.ReplaceAll(value, "&", "&amp;")
	value = strings.ReplaceAll(value, "<", "&lt;")
	value = strings.ReplaceAll(value, ">", "&gt;")
	return value
}

type BackupService struct {
	ctx    context.Context
	dbPath string
}

func NewBackupService(ctx context.Context, dbPath string) *BackupService {
	return &BackupService{ctx: ctx, dbPath: dbPath}
}

func (s *BackupService) Backup() (string, error) {
	dir, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: "Escolha a pasta para salvar o backup"})
	if err != nil || dir == "" {
		return "", errors.New("backup cancelado")
	}
	dst := filepath.Join(dir, "movfit_estoque_backup_"+time.Now().Format("20060102_150405")+".db")
	return dst, copyFile(s.dbPath, dst)
}

func (s *BackupService) Restore() error {
	file, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: "Escolha o arquivo de backup", Filters: []runtime.FileFilter{{DisplayName: "SQLite", Pattern: "*.db"}}})
	if err != nil || file == "" {
		return errors.New("restauracao cancelada")
	}
	return copyFile(file, s.dbPath)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
