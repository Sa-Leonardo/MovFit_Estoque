package handlers

import "database/sql"

type API struct {
	DB *sql.DB
}

func NewAPI(db *sql.DB) *API {
	return &API{DB: db}
}
