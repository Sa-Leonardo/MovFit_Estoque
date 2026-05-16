package handlers

import (
	"database/sql"
	"net/http"

	"academia-estoque/backend/models"

	"github.com/gin-gonic/gin"
)

func (api *API) ListarMovimentacoes(c *gin.Context) {
	rows, err := api.DB.Query(`SELECT m.id, m.produto_id, p.nome, m.tipo, m.quantidade, m.observacao, m.data
		FROM movimentacoes m
		INNER JOIN produtos p ON p.id = m.produto_id
		ORDER BY m.data DESC, m.id DESC
		LIMIT 200`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar movimentacoes"})
		return
	}
	defer rows.Close()

	movimentacoes := make([]models.Movimentacao, 0)
	for rows.Next() {
		var m models.Movimentacao
		if err := rows.Scan(&m.ID, &m.ProdutoID, &m.ProdutoNome, &m.Tipo, &m.Quantidade, &m.Observacao, &m.Data); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao ler movimentacoes"})
			return
		}
		movimentacoes = append(movimentacoes, m)
	}

	c.JSON(http.StatusOK, movimentacoes)
}

func (api *API) CriarMovimentacao(c *gin.Context) {
	var input models.MovimentacaoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "produto, tipo e quantidade sao obrigatorios"})
		return
	}

	input.Observacao = normalize(input.Observacao)
	if input.ProdutoID <= 0 || input.Quantidade <= 0 || (input.Tipo != "entrada" && input.Tipo != "saida") {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "dados da movimentacao invalidos"})
		return
	}

	tx, err := api.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao iniciar movimentacao"})
		return
	}
	defer tx.Rollback()

	var estoqueAtual int
	err = tx.QueryRow("SELECT quantidade FROM produtos WHERE id = ?", input.ProdutoID).Scan(&estoqueAtual)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"erro": "produto nao encontrado"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao buscar produto"})
		return
	}

	novaQuantidade := estoqueAtual + input.Quantidade
	if input.Tipo == "saida" {
		novaQuantidade = estoqueAtual - input.Quantidade
	}
	if novaQuantidade < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "estoque insuficiente"})
		return
	}

	if _, err := tx.Exec("UPDATE produtos SET quantidade = ? WHERE id = ?", novaQuantidade, input.ProdutoID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao atualizar estoque"})
		return
	}

	result, err := tx.Exec(`INSERT INTO movimentacoes (produto_id, tipo, quantidade, observacao)
		VALUES (?, ?, ?, ?)`, input.ProdutoID, input.Tipo, input.Quantidade, input.Observacao)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao registrar movimentacao"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao concluir movimentacao"})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"id": id, "mensagem": "movimentacao registrada", "quantidade_atual": novaQuantidade})
}
