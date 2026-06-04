package backend

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

type Product struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Barcode     string  `json:"barcode"`
	CostPrice   float64 `json:"cost_price"`
	SalePrice   float64 `json:"sale_price"`
	Quantity    int64   `json:"quantity"`
	MinStock    int64   `json:"min_stock"`
	Supplier    string  `json:"supplier"`
	Description string  `json:"description"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type Movement struct {
	ID          int64   `json:"id"`
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	Type        string  `json:"type"`
	Quantity    int64   `json:"quantity"`
	Observation string  `json:"observation"`
	Responsible string  `json:"responsible"`
	UnitPrice   float64 `json:"unit_price"`
	CreatedAt   string  `json:"created_at"`
}

type Settings struct {
	ID           int64  `json:"id"`
	GymName      string `json:"gym_name"`
	LogoPath     string `json:"logo_path"`
	Theme        string `json:"theme"`
	AutoBackup   bool   `json:"auto_backup"`
	BackupFolder string `json:"backup_folder"`
	UpdatedAt    string `json:"updated_at"`
}

type LoginResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

type ListProductsRequest struct {
	Search   string `json:"search"`
	Category string `json:"category"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	SortBy   string `json:"sort_by"`
	SortDir  string `json:"sort_dir"`
}

type ProductListResponse struct {
	Items      []Product `json:"items"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	Categories []string  `json:"categories"`
}

type Dashboard struct {
	TotalProducts  int64             `json:"total_products"`
	LowStockCount  int64             `json:"low_stock_count"`
	StockValue     float64           `json:"stock_value"`
	MonthlyEntries float64           `json:"monthly_entries"`
	MonthlyOutputs float64           `json:"monthly_outputs"`
	TopSellers     []TopSeller       `json:"top_sellers"`
	Chart          []MovementSummary `json:"chart"`
	LowStock       []Product         `json:"low_stock"`
}

type TopSeller struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int64  `json:"quantity"`
}

type MovementSummary struct {
	Day     string  `json:"day"`
	Entries float64 `json:"entries"`
	Outputs float64 `json:"outputs"`
}

type ReportFilters struct {
	Type     string `json:"type"`
	FromDate string `json:"from_date"`
	ToDate   string `json:"to_date"`
	Format   string `json:"format"`
}
