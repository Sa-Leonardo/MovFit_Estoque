package main

import (
	"log"

	"academia-estoque/backend/database"
	"academia-estoque/backend/handlers"
	"academia-estoque/backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("erro ao conectar ao banco: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("erro ao executar migrations: %v", err)
	}

	if err := database.Backup(db); err != nil {
		log.Printf("backup inicial nao realizado: %v", err)
	}

	app := gin.Default()
	app.Static("/assets", "./assets")
	app.StaticFile("/", "./frontend/dashboard.html")
	app.StaticFile("/app/dashboard", "./frontend/dashboard.html")
	app.StaticFile("/app/produtos", "./frontend/produtos.html")
	app.StaticFile("/app/movimentacoes", "./frontend/movimentacoes.html")

	api := handlers.NewAPI(db)
	routes.Register(app, api)

	log.Println("Sistema iniciado em http://localhost:8080")
	if err := app.Run(":8080"); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
