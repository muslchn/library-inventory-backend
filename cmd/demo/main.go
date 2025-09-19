package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/infrastructure"
	"github.com/muslchn/library-inventory-backend/internal/repository"
	"github.com/muslchn/library-inventory-backend/internal/usecase"
	"github.com/muslchn/library-inventory-backend/pkg/seeder"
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

	// Initialize seeder
	seedInstance := seeder.NewSeeder(bookRepo, loanRepo)

	ctx := context.Background()

	log.Println("=== LIBRARY INVENTORY DEMO ===")
	log.Println()

	// Seed dummy data
	log.Println("1. SEEDING DUMMY DATA")
	log.Println("====================")
	if err := seedInstance.SeedData(ctx); err != nil {
		log.Fatal("Failed to seed data:", err)
	}
	log.Println()

	// Demonstrate Book operations
	log.Println("2. BOOK OPERATIONS DEMO")
	log.Println("=======================")
	demonstrateBookOperations(ctx, bookUseCase)
	log.Println()

	// Demonstrate Loan Transaction operations
	log.Println("3. LOAN TRANSACTION OPERATIONS DEMO")
	log.Println("===================================")
	demonstrateLoanOperations(ctx, loanUseCase)
	log.Println()

	log.Println("=== DEMO COMPLETED SUCCESSFULLY ===")
	log.Println()
	log.Println("Server can be started with: go run cmd/main.go")
	log.Println("API endpoints available at: http://localhost:8080/api")
	log.Println("Health check: http://localhost:8080/health")
}

func demonstrateBookOperations(ctx context.Context, bookUseCase *usecase.BookUseCase) {
	// Get all books
	log.Println("📚 Retrieving all books:")
	books, err := bookUseCase.GetAllBooks(ctx)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	for _, book := range books {
		log.Printf("  - ID: %d | %s (%d) by %s",
			book.ID, book.JudulBuku, book.TahunPenerbitan, book.NamaPengarang)
	}
	log.Println()

	// Get book by ID
	if len(books) > 0 {
		log.Printf("📖 Retrieving book details for ID %d:", books[0].ID)
		book, err := bookUseCase.GetBookByID(ctx, books[0].ID)
		if err != nil {
			log.Printf("Error: %v", err)
		} else {
			bookJSON, _ := json.MarshalIndent(book, "  ", "  ")
			log.Printf("  Book Details:\n  %s", string(bookJSON))
		}
		log.Println()
	}

	// Create a new book
	log.Println("➕ Creating a new book:")
	newBookReq := domain.BookRequest{
		JudulBuku:       "RESTful API dengan Go dan Fiber",
		TahunPenerbitan: 2024,
		NamaPengarang:   "Tech Writer Indonesia",
	}

	newBook, err := bookUseCase.CreateBook(ctx, newBookReq)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		log.Printf("  ✓ New book created: %s (ID: %d)", newBook.JudulBuku, newBook.ID)
	}
	log.Println()
}

func demonstrateLoanOperations(ctx context.Context, loanUseCase *usecase.LoanTransactionUseCase) {
	// Get all loan transactions
	log.Println("📋 Retrieving all loan transactions:")
	transactions, err := loanUseCase.GetAllLoanTransactions(ctx)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	for _, transaction := range transactions {
		log.Printf("  - ID: %d | %s borrowed '%s' on %s (Return: %s)",
			transaction.ID,
			transaction.NamaPeminjam,
			transaction.Book.JudulBuku,
			transaction.TanggalPeminjaman,
			transaction.TanggalPengembalian)
	}
	log.Println()

	// Get loan transaction by ID
	if len(transactions) > 0 {
		log.Printf("📄 Retrieving loan transaction details for ID %d:", transactions[0].ID)
		transaction, err := loanUseCase.GetLoanTransactionByID(ctx, transactions[0].ID)
		if err != nil {
			log.Printf("Error: %v", err)
		} else {
			transactionJSON, _ := json.MarshalIndent(transaction, "  ", "  ")
			log.Printf("  Transaction Details:\n  %s", string(transactionJSON))
		}
		log.Println()
	}

	// Create a new loan transaction
	log.Println("➕ Creating a new loan transaction:")
	newLoanReq := domain.LoanTransactionRequest{
		TanggalPeminjaman: time.Now(),
		NamaPeminjam:      "Demo User",
		BookID:            1, // Assuming book with ID 1 exists
	}

	newLoan, err := loanUseCase.CreateLoanTransaction(ctx, newLoanReq)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		log.Printf("  ✓ New loan transaction created: %s borrowed book ID %d (Loan ID: %d)",
			newLoan.NamaPeminjam, newLoan.BookID, newLoan.ID)
		log.Printf("  ✓ Loan Date: %s, Return Date: %s",
			newLoan.TanggalPeminjaman, newLoan.TanggalPengembalian)
	}
	log.Println()

	// Get loan transactions by book ID
	log.Println("📚 Retrieving loan transactions for book ID 1:")
	bookTransactions, err := loanUseCase.GetLoanTransactionsByBookID(ctx, 1)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		log.Printf("  Found %d loan transactions for this book:", len(bookTransactions))
		for _, transaction := range bookTransactions {
			log.Printf("    - %s borrowed on %s (Return: %s)",
				transaction.NamaPeminjam,
				transaction.TanggalPeminjaman,
				transaction.TanggalPengembalian)
		}
	}
	log.Println()
}
