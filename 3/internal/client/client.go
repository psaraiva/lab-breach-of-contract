package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"lab-breach-of-contract/pkg/contract"
)

const (
	externalAPIBase = "http://localhost:7777"
	apiName         = "books-api"
	actionListBooks = "list-books"
)

// Book representa o contrato esperado da API externa.
// Campos marcados com jsonschema:"required" são obrigatórios no JSON Schema gerado:
// sua ausência bloqueia o fluxo e impede a entrega de valor.
// Campos sem essa marcação são opcionais: violações são reportadas ao observer
// mas não interrompem o fluxo.
type Book struct {
	ID       string  `json:"id"       jsonschema:"required"`
	Name     string  `json:"name"     jsonschema:"required"`
	Value    float64 `json:"value"    jsonschema:"required"`
	Quantity int     `json:"quantity"`
}

// BooksClient consome a API externa de livros.
// Não usa wrapper HTTP: chama o validador de schema diretamente após receber
// o []byte bruto, notifica o observer e prossegue com o Unmarshal.
type BooksClient struct {
	http     *http.Client
	observer contract.ContractObserver
}

func NewBooksClient(observer contract.ContractObserver) *BooksClient {
	return &BooksClient{
		http:     &http.Client{},
		observer: observer,
	}
}

func (c *BooksClient) ListBooks() ([]Book, error) {
	resp, err := c.http.Get(externalAPIBase + "/sabotage")
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http get: status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("leitura do body: %w", err)
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("deserialização do envelope: %w", err)
	}

	var books []Book
	violations := contract.ValidateRaw(envelope.Data, &books)

	if len(violations) > 0 {
		c.observer.Notify(contract.ViolationGroup{
			API:        apiName,
			Action:     actionListBooks,
			Violations: violations,
		})

		for _, v := range violations {
			if v.Blocking {
				return nil, fmt.Errorf("%w: campo=%s motivo=%s", contract.ErrBlockingViolation, v.Field, v.Message)
			}
		}
	}

	if err := json.Unmarshal(envelope.Data, &books); err != nil {
		return nil, fmt.Errorf("deserialização: %w", err)
	}
	return books, nil
}
