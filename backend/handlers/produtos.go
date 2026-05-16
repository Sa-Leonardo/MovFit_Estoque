package handlers

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"academia-estoque/backend/models"

	"github.com/gin-gonic/gin"
)

func (api *API) ListarProdutos(c *gin.Context) {
	busca := "%" + normalize(c.Query("busca")) + "%"
	categoria := normalize(c.Query("categoria"))
	baixo := c.Query("baixo") == "1"

	query := `SELECT id, nome, categoria, quantidade, preco, fornecedor, codigo, criado_em
		FROM produtos
		WHERE (nome LIKE ? OR categoria LIKE ? OR fornecedor LIKE ? OR codigo LIKE ?)`
	args := []any{busca, busca, busca, busca}

	if categoria != "" {
		query += " AND categoria = ?"
		args = append(args, categoria)
	}
	if baixo {
		query += " AND quantidade <= 5"
	}
	query += " ORDER BY nome ASC"

	rows, err := api.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao listar produtos"})
		return
	}
	defer rows.Close()

	produtos := make([]models.Produto, 0)
	for rows.Next() {
		var p models.Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Categoria, &p.Quantidade, &p.Preco, &p.Fornecedor, &p.Codigo, &p.CriadoEm); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao ler produtos"})
			return
		}
		produtos = append(produtos, p)
	}

	c.JSON(http.StatusOK, produtos)
}

func (api *API) CriarProduto(c *gin.Context) {
	var input models.ProdutoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "nome do produto e obrigatorio"})
		return
	}

	input.Nome = normalize(input.Nome)
	input.Categoria = normalize(input.Categoria)
	input.Fornecedor = normalize(input.Fornecedor)
	input.Codigo = normalize(input.Codigo)

	if input.Nome == "" || input.Quantidade < 0 || input.Preco < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "dados do produto invalidos"})
		return
	}

	result, err := api.DB.Exec(`INSERT INTO produtos (nome, categoria, quantidade, preco, fornecedor, codigo)
		VALUES (?, ?, ?, ?, ?, ?)`, input.Nome, input.Categoria, input.Quantidade, input.Preco, input.Fornecedor, input.Codigo)
	if err != nil {
		if isUniqueConstraint(err) {
			c.JSON(http.StatusConflict, gin.H{"erro": "codigo ja cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao criar produto"})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(http.StatusCreated, gin.H{"id": id, "mensagem": "produto criado"})
}

func (api *API) AtualizarProduto(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	var input models.ProdutoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "dados invalidos"})
		return
	}

	input.Nome = normalize(input.Nome)
	input.Categoria = normalize(input.Categoria)
	input.Fornecedor = normalize(input.Fornecedor)
	input.Codigo = normalize(input.Codigo)

	if input.Nome == "" || input.Quantidade < 0 || input.Preco < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "dados do produto invalidos"})
		return
	}

	result, err := api.DB.Exec(`UPDATE produtos
		SET nome = ?, categoria = ?, quantidade = ?, preco = ?, fornecedor = ?, codigo = ?
		WHERE id = ?`, input.Nome, input.Categoria, input.Quantidade, input.Preco, input.Fornecedor, input.Codigo, id)
	if err != nil {
		if isUniqueConstraint(err) {
			c.JSON(http.StatusConflict, gin.H{"erro": "codigo ja cadastrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao atualizar produto"})
		return
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"erro": "produto nao encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "produto atualizado"})
}

func (api *API) ExcluirProduto(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	result, err := api.DB.Exec("DELETE FROM produtos WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao excluir produto"})
		return
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"erro": "produto nao encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "produto excluido"})
}

func (api *API) ExportarProdutosCSV(c *gin.Context) {
	rows, err := api.DB.Query(`SELECT id, nome, categoria, quantidade, preco, fornecedor, codigo, criado_em
		FROM produtos ORDER BY nome ASC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao exportar produtos"})
		return
	}
	defer rows.Close()

	c.Header("Content-Disposition", "attachment; filename=produtos.csv")
	c.Header("Content-Type", "text/csv; charset=utf-8")

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"id", "nome", "categoria", "quantidade", "preco", "fornecedor", "codigo", "criado_em"})

	for rows.Next() {
		var p models.Produto
		if err := rows.Scan(&p.ID, &p.Nome, &p.Categoria, &p.Quantidade, &p.Preco, &p.Fornecedor, &p.Codigo, &p.CriadoEm); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao ler produtos"})
			return
		}
		_ = writer.Write([]string{
			strconv.FormatInt(p.ID, 10),
			p.Nome,
			p.Categoria,
			strconv.Itoa(p.Quantidade),
			fmt.Sprintf("%.2f", p.Preco),
			p.Fornecedor,
			p.Codigo,
			p.CriadoEm,
		})
	}
	writer.Flush()
}

func getProdutoByID(db *sql.DB, id int64) (models.Produto, error) {
	var p models.Produto
	err := db.QueryRow(`SELECT id, nome, categoria, quantidade, preco, fornecedor, codigo, criado_em
		FROM produtos WHERE id = ?`, id).Scan(&p.ID, &p.Nome, &p.Categoria, &p.Quantidade, &p.Preco, &p.Fornecedor, &p.Codigo, &p.CriadoEm)
	return p, err
}
