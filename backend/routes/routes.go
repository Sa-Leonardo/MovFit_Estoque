package routes

import (
	"academia-estoque/backend/handlers"

	"github.com/gin-gonic/gin"
)

func Register(app *gin.Engine, api *handlers.API) {
	app.GET("/api/produtos", api.ListarProdutos)
	app.POST("/api/produtos", api.CriarProduto)
	app.PUT("/api/produtos/:id", api.AtualizarProduto)
	app.DELETE("/api/produtos/:id", api.ExcluirProduto)
	app.GET("/api/produtos/exportar", api.ExportarProdutosCSV)

	app.GET("/api/movimentacoes", api.ListarMovimentacoes)
	app.POST("/api/movimentacoes", api.CriarMovimentacao)

	app.GET("/api/dashboard", api.Dashboard)
	app.POST("/api/backup", api.Backup)

	// Rotas REST no formato solicitado.
	app.GET("/produtos", api.ListarProdutos)
	app.POST("/produtos", api.CriarProduto)
	app.PUT("/produtos/:id", api.AtualizarProduto)
	app.DELETE("/produtos/:id", api.ExcluirProduto)
	app.GET("/movimentacoes", api.ListarMovimentacoes)
	app.POST("/movimentacoes", api.CriarMovimentacao)
	app.GET("/dashboard", api.Dashboard)
}
