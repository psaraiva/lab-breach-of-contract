package client

import (
	"lab-breach-of-contract/contract"
)

const externalAPIBase = "http://localhost:7777"

// Book representa o contrato esperado da API externa.
// Campos marcados com contract:"required" são obrigatórios: sua ausência ou
// incompatibilidade de tipo bloqueia o fluxo e impede a entrega de valor.
// Campos sem essa marcação são opcionais: violações são reportadas ao observer
// mas não interrompem o fluxo.
type Book struct {
	ID       string  `json:"id"       contract:"required"`
	Name     string  `json:"name"     contract:"required"`
	Value    float64 `json:"value"    contract:"required"`
	Quantity int     `json:"quantity"`
}

// BooksClient consome a API externa de livros via ContractAwareClient.
type BooksClient struct {
	aware *contract.ContractAwareClient
}

func NewBooksClient(observer contract.ContractObserver) *BooksClient {
	return &BooksClient{
		aware: contract.NewContractAwareClient(observer),
	}
}

func (c *BooksClient) ListBooks() ([]Book, error) {
	var books []Book
	if err := c.aware.GetJSON(externalAPIBase+"/sabotage", &books); err != nil {
		return nil, err
	}
	return books, nil
}
