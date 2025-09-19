package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/repository"
)

// LoanTransactionUseCase handles business logic for loan transaction operations
type LoanTransactionUseCase struct {
	loanRepo repository.LoanTransactionRepository
	bookRepo repository.BookRepository
}

// NewLoanTransactionUseCase creates a new instance of LoanTransactionUseCase
func NewLoanTransactionUseCase(loanRepo repository.LoanTransactionRepository, bookRepo repository.BookRepository) *LoanTransactionUseCase {
	return &LoanTransactionUseCase{
		loanRepo: loanRepo,
		bookRepo: bookRepo,
	}
}

// CreateLoanTransaction creates a new loan transaction
func (uc *LoanTransactionUseCase) CreateLoanTransaction(ctx context.Context, req domain.LoanTransactionRequest) (*domain.LoanTransactionResponse, error) {
	// Validate that the book exists
	book, err := uc.bookRepo.GetByID(ctx, req.BookID)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	// Validate business rules
	if req.TanggalPeminjaman.After(time.Now()) {
		return nil, fmt.Errorf("tanggal peminjaman tidak boleh di masa depan")
	}

	transaction := &domain.LoanTransaction{
		TanggalPeminjaman: req.TanggalPeminjaman,
		NamaPeminjam:      req.NamaPeminjam,
		BookID:            req.BookID,
	}

	err = uc.loanRepo.Create(ctx, transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to create loan transaction: %w", err)
	}

	return &domain.LoanTransactionResponse{
		ID:                  transaction.ID,
		TanggalPeminjaman:   transaction.TanggalPeminjaman.Format("2006-01-02"),
		TanggalPengembalian: transaction.TanggalPengembalian.Format("2006-01-02"),
		NamaPeminjam:        transaction.NamaPeminjam,
		BookID:              transaction.BookID,
		Book: domain.BookResponse{
			ID:              book.ID,
			JudulBuku:       book.JudulBuku,
			TahunPenerbitan: book.TahunPenerbitan,
			NamaPengarang:   book.NamaPengarang,
			CreatedAt:       book.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       book.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
		CreatedAt: transaction.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: transaction.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// GetLoanTransactionByID retrieves a loan transaction by its ID
func (uc *LoanTransactionUseCase) GetLoanTransactionByID(ctx context.Context, id uint) (*domain.LoanTransactionResponse, error) {
	transaction, err := uc.loanRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("loan transaction not found: %w", err)
	}

	return &domain.LoanTransactionResponse{
		ID:                  transaction.ID,
		TanggalPeminjaman:   transaction.TanggalPeminjaman.Format("2006-01-02"),
		TanggalPengembalian: transaction.TanggalPengembalian.Format("2006-01-02"),
		NamaPeminjam:        transaction.NamaPeminjam,
		BookID:              transaction.BookID,
		Book: domain.BookResponse{
			ID:              transaction.Book.ID,
			JudulBuku:       transaction.Book.JudulBuku,
			TahunPenerbitan: transaction.Book.TahunPenerbitan,
			NamaPengarang:   transaction.Book.NamaPengarang,
			CreatedAt:       transaction.Book.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       transaction.Book.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
		CreatedAt: transaction.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: transaction.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// GetAllLoanTransactions retrieves all loan transactions
func (uc *LoanTransactionUseCase) GetAllLoanTransactions(ctx context.Context) ([]domain.LoanTransactionResponse, error) {
	transactions, err := uc.loanRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve loan transactions: %w", err)
	}

	var responses []domain.LoanTransactionResponse
	for _, transaction := range transactions {
		responses = append(responses, domain.LoanTransactionResponse{
			ID:                  transaction.ID,
			TanggalPeminjaman:   transaction.TanggalPeminjaman.Format("2006-01-02"),
			TanggalPengembalian: transaction.TanggalPengembalian.Format("2006-01-02"),
			NamaPeminjam:        transaction.NamaPeminjam,
			BookID:              transaction.BookID,
			Book: domain.BookResponse{
				ID:              transaction.Book.ID,
				JudulBuku:       transaction.Book.JudulBuku,
				TahunPenerbitan: transaction.Book.TahunPenerbitan,
				NamaPengarang:   transaction.Book.NamaPengarang,
				CreatedAt:       transaction.Book.CreatedAt.Format("2006-01-02 15:04:05"),
				UpdatedAt:       transaction.Book.UpdatedAt.Format("2006-01-02 15:04:05"),
			},
			CreatedAt: transaction.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: transaction.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, nil
}

// GetLoanTransactionsByBookID retrieves all loan transactions for a specific book
func (uc *LoanTransactionUseCase) GetLoanTransactionsByBookID(ctx context.Context, bookID uint) ([]domain.LoanTransactionResponse, error) {
	// Validate that the book exists
	_, err := uc.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	transactions, err := uc.loanRepo.GetByBookID(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve loan transactions: %w", err)
	}

	var responses []domain.LoanTransactionResponse
	for _, transaction := range transactions {
		responses = append(responses, domain.LoanTransactionResponse{
			ID:                  transaction.ID,
			TanggalPeminjaman:   transaction.TanggalPeminjaman.Format("2006-01-02"),
			TanggalPengembalian: transaction.TanggalPengembalian.Format("2006-01-02"),
			NamaPeminjam:        transaction.NamaPeminjam,
			BookID:              transaction.BookID,
			Book: domain.BookResponse{
				ID:              transaction.Book.ID,
				JudulBuku:       transaction.Book.JudulBuku,
				TahunPenerbitan: transaction.Book.TahunPenerbitan,
				NamaPengarang:   transaction.Book.NamaPengarang,
				CreatedAt:       transaction.Book.CreatedAt.Format("2006-01-02 15:04:05"),
				UpdatedAt:       transaction.Book.UpdatedAt.Format("2006-01-02 15:04:05"),
			},
			CreatedAt: transaction.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: transaction.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, nil
}
