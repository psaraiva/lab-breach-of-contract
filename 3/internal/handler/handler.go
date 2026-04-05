package handler

import (
	"errors"

	"lab-breach-of-contract/pkg/contract"
	"lab-breach-of-contract/internal/client"

	"github.com/gofiber/fiber/v2"
)

// BooksHandler orquestra a chamada ao BooksClient e traduz o resultado
// para a resposta HTTP.
type BooksHandler struct {
	client *client.BooksClient
}

func NewBooksHandler(client *client.BooksClient) *BooksHandler {
	return &BooksHandler{client: client}
}

func (h *BooksHandler) ListBooks(c *fiber.Ctx) error {
	books, err := h.client.ListBooks()
	if err != nil {
		if errors.Is(err, contract.ErrBlockingViolation) {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error": "resposta da API externa viola o contrato obrigatório",
			})
		}
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": "falha ao consultar API externa",
		})
	}
	return c.JSON(books)
}
