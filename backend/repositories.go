package backend

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct{ db *sql.DB }

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) FindByUsername(username string) (User, error) {
	var user User
	err := r.db.QueryRow(`SELECT id, username, password_hash, created_at FROM users WHERE username = ?`, strings.TrimSpace(username)).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) VerifyPassword(user User, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil
}

type ProductRepository struct{ db *sql.DB }

func NewProductRepository(db *sql.DB) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) List(req ListProductsRequest) (ProductListResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	allowedSort := map[string]string{
		"name": "name", "category": "category", "quantity": "quantity", "cost_price": "cost_price", "sale_price": "sale_price", "created_at": "created_at",
	}
	sortBy := allowedSort[req.SortBy]
	if sortBy == "" {
		sortBy = "name"
	}
	sortDir := "ASC"
	if strings.EqualFold(req.SortDir, "desc") {
		sortDir = "DESC"
	}

	where := []string{"1=1"}
	args := []interface{}{}
	if strings.TrimSpace(req.Search) != "" {
		where = append(where, `(name LIKE ? ESCAPE '\' OR barcode LIKE ? ESCAPE '\' OR supplier LIKE ? ESCAPE '\')`)
		term := "%" + sanitizeLike(req.Search) + "%"
		args = append(args, term, term, term)
	}
	if strings.TrimSpace(req.Category) != "" {
		where = append(where, `category = ?`)
		args = append(args, strings.TrimSpace(req.Category))
	}
	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM products WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return ProductListResponse{}, err
	}
	argsWithLimit := append(args, req.PageSize, (req.Page-1)*req.PageSize)
	rows, err := r.db.Query(fmt.Sprintf(`SELECT id, name, category, barcode, cost_price, sale_price, quantity, min_stock, supplier, description, created_at, updated_at
		FROM products WHERE %s ORDER BY %s %s LIMIT ? OFFSET ?`, whereSQL, sortBy, sortDir), argsWithLimit...)
	if err != nil {
		return ProductListResponse{}, err
	}
	defer rows.Close()
	products := []Product{}
	for rows.Next() {
		var p Product
		if err := scanProduct(rows, &p); err != nil {
			return ProductListResponse{}, err
		}
		products = append(products, p)
	}
	categories, err := r.Categories()
	if err != nil {
		return ProductListResponse{}, err
	}
	return ProductListResponse{Items: products, Total: total, Page: req.Page, PageSize: req.PageSize, Categories: categories}, rows.Err()
}

func (r *ProductRepository) Categories() ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT category FROM products WHERE category <> '' ORDER BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	categories := []string{}
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func (r *ProductRepository) Save(p Product) (Product, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Category = strings.TrimSpace(p.Category)
	if p.Name == "" || p.Category == "" {
		return Product{}, errors.New("nome e categoria sao obrigatorios")
	}
	if p.CostPrice < 0 || p.SalePrice < 0 || p.Quantity < 0 || p.MinStock < 0 {
		return Product{}, errors.New("valores numericos nao podem ser negativos")
	}
	if p.ID == 0 {
		res, err := r.db.Exec(`INSERT INTO products (name, category, barcode, cost_price, sale_price, quantity, min_stock, supplier, description)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, p.Name, p.Category, strings.TrimSpace(p.Barcode), p.CostPrice, p.SalePrice, p.Quantity, p.MinStock, strings.TrimSpace(p.Supplier), strings.TrimSpace(p.Description))
		if err != nil {
			return Product{}, err
		}
		p.ID, _ = res.LastInsertId()
	} else {
		if _, err := r.db.Exec(`UPDATE products SET name=?, category=?, barcode=?, cost_price=?, sale_price=?, quantity=?, min_stock=?, supplier=?, description=?, updated_at=datetime('now','localtime') WHERE id=?`,
			p.Name, p.Category, strings.TrimSpace(p.Barcode), p.CostPrice, p.SalePrice, p.Quantity, p.MinStock, strings.TrimSpace(p.Supplier), strings.TrimSpace(p.Description), p.ID); err != nil {
			return Product{}, err
		}
	}
	return r.Find(p.ID)
}

func (r *ProductRepository) Find(id int64) (Product, error) {
	var p Product
	err := r.db.QueryRow(`SELECT id, name, category, barcode, cost_price, sale_price, quantity, min_stock, supplier, description, created_at, updated_at FROM products WHERE id=?`, id).Scan(
		&p.ID, &p.Name, &p.Category, &p.Barcode, &p.CostPrice, &p.SalePrice, &p.Quantity, &p.MinStock, &p.Supplier, &p.Description, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func (r *ProductRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM products WHERE id=?`, id)
	return err
}

func (r *ProductRepository) LowStock(limit int) ([]Product, error) {
	rows, err := r.db.Query(`SELECT id, name, category, barcode, cost_price, sale_price, quantity, min_stock, supplier, description, created_at, updated_at
		FROM products WHERE quantity <= min_stock ORDER BY quantity ASC, name ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := []Product{}
	for rows.Next() {
		var p Product
		if err := scanProduct(rows, &p); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func scanProduct(rows interface{ Scan(dest ...interface{}) error }, p *Product) error {
	return rows.Scan(&p.ID, &p.Name, &p.Category, &p.Barcode, &p.CostPrice, &p.SalePrice, &p.Quantity, &p.MinStock, &p.Supplier, &p.Description, &p.CreatedAt, &p.UpdatedAt)
}

type MovementRepository struct{ db *sql.DB }

func NewMovementRepository(db *sql.DB) *MovementRepository { return &MovementRepository{db: db} }

func (r *MovementRepository) List() ([]Movement, error) {
	rows, err := r.db.Query(`SELECT m.id, m.product_id, p.name, m.type, m.quantity, m.observation, m.responsible, m.unit_price, m.created_at
		FROM movements m JOIN products p ON p.id = m.product_id ORDER BY m.created_at DESC, m.id DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Movement{}
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.ProductName, &m.Type, &m.Quantity, &m.Observation, &m.Responsible, &m.UnitPrice, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

type SettingsRepository struct{ db *sql.DB }

func NewSettingsRepository(db *sql.DB) *SettingsRepository { return &SettingsRepository{db: db} }

func (r *SettingsRepository) Get() (Settings, error) {
	var s Settings
	var auto int
	err := r.db.QueryRow(`SELECT id, gym_name, logo_path, theme, auto_backup, backup_folder, updated_at FROM settings WHERE id=1`).
		Scan(&s.ID, &s.GymName, &s.LogoPath, &s.Theme, &auto, &s.BackupFolder, &s.UpdatedAt)
	s.AutoBackup = auto == 1
	return s, err
}

func (r *SettingsRepository) Save(s Settings) (Settings, error) {
	auto := 0
	if s.AutoBackup {
		auto = 1
	}
	_, err := r.db.Exec(`UPDATE settings SET gym_name=?, logo_path=?, theme=?, auto_backup=?, backup_folder=?, updated_at=datetime('now','localtime') WHERE id=1`,
		strings.TrimSpace(s.GymName), strings.TrimSpace(s.LogoPath), s.Theme, auto, strings.TrimSpace(s.BackupFolder))
	if err != nil {
		return Settings{}, err
	}
	return r.Get()
}
