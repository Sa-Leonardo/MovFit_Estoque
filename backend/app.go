package backend

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
)

type App struct {
	ctx      context.Context
	db       *Database
	products *ProductRepository
	movements *MovementRepository
	users    *UserRepository
	settings *SettingsRepository
}

func NewApp() (*App, error) {
	db, err := NewDatabase()
	if err != nil {
		return nil, err
	}
	return &App{
		db: db,
		products: NewProductRepository(db.db),
		movements: NewMovementRepository(db.db),
		users: NewUserRepository(db.db),
		settings: NewSettingsRepository(db.db),
	}, nil
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) Login(username, password string) (LoginResponse, error) {
	user, err := a.users.FindByUsername(username)
	if err != nil {
		return LoginResponse{}, errors.New("usuario ou senha invalidos")
	}
	if !a.users.VerifyPassword(user, password) {
		return LoginResponse{}, errors.New("usuario ou senha invalidos")
	}
	return LoginResponse{User: user, Token: randomToken()}, nil
}

func (a *App) GetDashboard() (Dashboard, error) {
	return NewDashboardService(a.products, a.movements).GetDashboard()
}

func (a *App) ListProducts(req ListProductsRequest) (ProductListResponse, error) {
	return a.products.List(req)
}

func (a *App) SaveProduct(product Product) (Product, error) {
	return a.products.Save(product)
}

func (a *App) DeleteProduct(id int64) error {
	return a.products.Delete(id)
}

func (a *App) ListMovements() ([]Movement, error) {
	return a.movements.List()
}

func (a *App) CreateMovement(movement Movement) (Movement, error) {
	return NewMovementService(a.db.db, a.products, a.movements).Create(movement)
}

func (a *App) GetSettings() (Settings, error) {
	return a.settings.Get()
}

func (a *App) SaveSettings(settings Settings) (Settings, error) {
	return a.settings.Save(settings)
}

func (a *App) ExportReport(filters ReportFilters) (string, error) {
	return NewReportService(a.db.db, a.ctx).Export(filters)
}

func (a *App) BackupDatabase() (string, error) {
	return NewBackupService(a.ctx, a.db.path).Backup()
}

func (a *App) RestoreBackup() error {
	return NewBackupService(a.ctx, a.db.path).Restore()
}

func randomToken() string {
	bytes := make([]byte, 24)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
