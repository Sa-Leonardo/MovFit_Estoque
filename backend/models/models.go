package models

type Produto struct {
	ID         int64   `json:"id"`
	Nome       string  `json:"nome"`
	Categoria  string  `json:"categoria"`
	Quantidade int     `json:"quantidade"`
	Preco      float64 `json:"preco"`
	Fornecedor string  `json:"fornecedor"`
	Codigo     string  `json:"codigo"`
	CriadoEm   string  `json:"criado_em"`
}

type ProdutoInput struct {
	Nome       string  `json:"nome" binding:"required"`
	Categoria  string  `json:"categoria"`
	Quantidade int     `json:"quantidade"`
	Preco      float64 `json:"preco"`
	Fornecedor string  `json:"fornecedor"`
	Codigo     string  `json:"codigo"`
}

type Movimentacao struct {
	ID          int64  `json:"id"`
	ProdutoID   int64  `json:"produto_id"`
	ProdutoNome string `json:"produto_nome"`
	Tipo        string `json:"tipo"`
	Quantidade  int    `json:"quantidade"`
	Observacao  string `json:"observacao"`
	Data        string `json:"data"`
}

type MovimentacaoInput struct {
	ProdutoID  int64  `json:"produto_id" binding:"required"`
	Tipo       string `json:"tipo" binding:"required"`
	Quantidade int    `json:"quantidade" binding:"required"`
	Observacao string `json:"observacao"`
}

type Dashboard struct {
	TotalProdutos         int64          `json:"total_produtos"`
	ProdutosEstoqueBaixo  int64          `json:"produtos_estoque_baixo"`
	ValorTotalEstoque     float64        `json:"valor_total_estoque"`
	MovimentacoesRecentes []Movimentacao `json:"movimentacoes_recentes"`
	ProdutosBaixoEstoque  []Produto      `json:"produtos_baixo_estoque"`
}
