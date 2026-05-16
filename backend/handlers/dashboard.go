package handlers

import (
	"net/http"

	"academia-estoque/backend/database"
	"academia-estoque/backend/models"

	"github.com/gin-gonic/gin"
)

func (api *API) Dashboard(c *gin.Context) {
	var data models.Dashboard

	if err := api.DB.QueryRow("SELECT COUNT(*) FROM produtos").Scan(&data.TotalProdutos); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar total de produtos"})
		return
	}
	if err := api.DB.QueryRow("SELECT COUNT(*) FROM produtos WHERE quantidade <= 5").Scan(&data.ProdutosEstoqueBaixo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar estoque baixo"})
		return
	}
	if err := api.DB.QueryRow("SELECT COALESCE(SUM(quantidade * preco), 0) FROM produtos").Scan(&data.ValorTotalEstoque); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar valor do estoque"})
		return
	}

	movs, err := api.recentes(8)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar movimentacoes recentes"})
		return
	}
	data.MovimentacoesRecentes = movs

	produtos, err := api.baixoEstoque()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao carregar produtos com estoque baixo"})
		return
	}
	data.ProdutosBaixoEstoque = produtos

	c.JSON(http.StatusOK, data)
}

func (api *API) Backup(c *gin.Context) {
	if err := database.Backup(api.DB); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao criar backup"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensagem": "backup criado"})
}

func (api *API) recentes(limit int) ([]models.Movimentacao, error) {
	rows, err := api.DB.Query(`SELECT m.id, m.produto_id, p.nome, m.tipo, m.quantidade, m.observacao, m.data
		FROM movimentacoes m
		INNER JOIN produtos p ON p.id = m.produto_id
		ORDER BY m.data DESC, m.id DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Movimentacao, 0)
	for rows.Next() {
		var m models.Movimentacao
		if err := rows.Scan(&m.ID, &m.ProdutoID, &m.ProdutoNome, &m.Tipo, &m.Quantidade, &m.Observacao, &m.Data); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (api *API) baixoEstoque() ([]models.Produto, error) {
	rows, err := api.DB.Query(`SELECT id, nome, categoria, quantidade, preco, fornecedor, codigo, criado_em
		FROM produtos WHERE quantidade <= 5 ORDER BY quantidade ASC, nome ASC LIMIT 8`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Produto, 0)
	for rows.Next() {
		var p models.Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Categoria, &p.Quantidade, &p.Preco, &p.Fornecedor, &p.Codigo, &p.CriadoEm); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}
