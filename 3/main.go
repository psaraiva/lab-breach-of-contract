package main

import (
	"log/slog"
	"os"

	"lab-breach-of-contract/pkg/contract"
	"lab-breach-of-contract/internal/client"
	"lab-breach-of-contract/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Gera e registra o JSON Schema para cada struct de resposta.
	// Ocorre uma única vez na inicialização; entra em pânico se o schema
	// for inválido, impedindo que a aplicação suba com contratos mal configurados.
	contract.Register[client.Book]()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	observer := contract.NewLogObserver(logger)

	booksClient := client.NewBooksClient(observer)
	booksHandler := handler.NewBooksHandler(booksClient)

	app := fiber.New()
	app.Get("/books/list", booksHandler.ListBooks)

	if err := app.Listen(":3000"); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}
