package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/muslchn/library-inventory-backend/internal/handler"
	"github.com/muslchn/library-inventory-backend/internal/infrastructure"
	"github.com/muslchn/library-inventory-backend/internal/repository"
	"github.com/muslchn/library-inventory-backend/internal/usecase"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	dbConfig := infrastructure.GetDatabaseConfig()
	db, err := infrastructure.NewDatabase(dbConfig)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := infrastructure.AutoMigrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize repositories
	bookRepo := repository.NewBookRepository(db)
	loanRepo := repository.NewLoanTransactionRepository(db)

	// Initialize use cases
	bookUseCase := usecase.NewBookUseCase(bookRepo)
	loanUseCase := usecase.NewLoanTransactionUseCase(loanRepo, bookRepo)

	// Initialize handlers
	bookHandler := handler.NewBookHandler(bookUseCase)
	loanHandler := handler.NewLoanTransactionHandler(loanUseCase)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": "Internal Server Error",
				"error":   err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	// Routes
	api := app.Group("/api")

	// Book routes
	books := api.Group("/books")
	books.Post("/", bookHandler.CreateBook)
	books.Get("/", bookHandler.GetAllBooks)
	books.Get("/:id", bookHandler.GetBookByID)
	books.Put("/:id", bookHandler.UpdateBook)
	books.Delete("/:id", bookHandler.DeleteBook)
	books.Get("/:bookId/loan-transactions", loanHandler.GetLoanTransactionsByBookID)

	// Loan transaction routes
	loans := api.Group("/loan-transactions")
	loans.Post("/", loanHandler.CreateLoanTransaction)
	loans.Get("/", loanHandler.GetAllLoanTransactions)
	loans.Get("/:id", loanHandler.GetLoanTransactionByID)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Library Inventory Backend is running",
		})
	})

	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
