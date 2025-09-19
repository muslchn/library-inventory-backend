package seeder

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/repository"
)

// Seeder handles dummy data creation
type Seeder struct {
	bookRepo repository.BookRepository
	loanRepo repository.LoanTransactionRepository
}

// NewSeeder creates a new seeder instance
func NewSeeder(bookRepo repository.BookRepository, loanRepo repository.LoanTransactionRepository) *Seeder {
	return &Seeder{
		bookRepo: bookRepo,
		loanRepo: loanRepo,
	}
}

// SeedData creates dummy data for the application
func (s *Seeder) SeedData(ctx context.Context) error {
	log.Println("Starting data seeding...")

	// Seed books
	books, err := s.seedBooks(ctx)
	if err != nil {
		return fmt.Errorf("failed to seed books: %w", err)
	}

	// Seed loan transactions
	err = s.seedLoanTransactions(ctx, books)
	if err != nil {
		return fmt.Errorf("failed to seed loan transactions: %w", err)
	}

	log.Println("Data seeding completed successfully!")
	return nil
}

// seedBooks creates dummy book data
func (s *Seeder) seedBooks(ctx context.Context) ([]*domain.Book, error) {
	books := []*domain.Book{
		{
			JudulBuku:       "Pemrograman Go untuk Pemula",
			TahunPenerbitan: 2023,
			NamaPengarang:   "Ahmad Wijaya",
		},
		{
			JudulBuku:       "Belajar Database MySQL",
			TahunPenerbitan: 2022,
			NamaPengarang:   "Siti Nurhaliza",
		},
		{
			JudulBuku:       "Clean Architecture dalam Go",
			TahunPenerbitan: 2024,
			NamaPengarang:   "Budi Santoso",
		},
		{
			JudulBuku:       "Microservices dengan Fiber",
			TahunPenerbitan: 2023,
			NamaPengarang:   "Diana Kusuma",
		},
		{
			JudulBuku:       "Algoritma dan Struktur Data",
			TahunPenerbitan: 2021,
			NamaPengarang:   "Rudi Hartono",
		},
	}

	var createdBooks []*domain.Book
	for _, book := range books {
		err := s.bookRepo.Create(ctx, book)
		if err != nil {
			return nil, fmt.Errorf("failed to create book %s: %w", book.JudulBuku, err)
		}
		createdBooks = append(createdBooks, book)
		log.Printf("✓ Book created: %s (ID: %d)", book.JudulBuku, book.ID)
	}

	return createdBooks, nil
}

// seedLoanTransactions creates dummy loan transaction data
func (s *Seeder) seedLoanTransactions(ctx context.Context, books []*domain.Book) error {
	if len(books) == 0 {
		return fmt.Errorf("no books available for loan transactions")
	}

	// Create loan transactions with different dates
	baseDate := time.Date(2024, 9, 1, 0, 0, 0, 0, time.UTC)

	loanTransactions := []*domain.LoanTransaction{
		{
			TanggalPeminjaman: baseDate,
			NamaPeminjam:      "John Doe",
			BookID:            books[0].ID,
		},
		{
			TanggalPeminjaman: baseDate.AddDate(0, 0, 2),
			NamaPeminjam:      "Jane Smith",
			BookID:            books[1].ID,
		},
		{
			TanggalPeminjaman: baseDate.AddDate(0, 0, 5),
			NamaPeminjam:      "Michael Johnson",
			BookID:            books[2].ID,
		},
		{
			TanggalPeminjaman: baseDate.AddDate(0, 0, 7),
			NamaPeminjam:      "Sarah Wilson",
			BookID:            books[0].ID, // Same book borrowed by different person
		},
		{
			TanggalPeminjaman: baseDate.AddDate(0, 0, 10),
			NamaPeminjam:      "David Brown",
			BookID:            books[3].ID,
		},
		{
			TanggalPeminjaman: baseDate.AddDate(0, 0, 12),
			NamaPeminjam:      "Lisa Davis",
			BookID:            books[4].ID,
		},
	}

	for _, transaction := range loanTransactions {
		err := s.loanRepo.Create(ctx, transaction)
		if err != nil {
			return fmt.Errorf("failed to create loan transaction for %s: %w", transaction.NamaPeminjam, err)
		}
		log.Printf("✓ Loan transaction created: %s borrowed book ID %d (Loan ID: %d)",
			transaction.NamaPeminjam, transaction.BookID, transaction.ID)
		log.Printf("  Loan Date: %s, Return Date: %s",
			transaction.TanggalPeminjaman.Format("2006-01-02"),
			transaction.TanggalPengembalian.Format("2006-01-02"))
	}

	return nil
}
