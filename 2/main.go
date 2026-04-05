package main

import (
	"log/slog"
	"os"

	"lab-breach-of-contract/contract"
	"lab-breach-of-contract/internal/client"
	"lab-breach-of-contract/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func main() {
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
