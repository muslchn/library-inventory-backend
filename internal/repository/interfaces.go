package repository

import (
	"context"

	"github.com/muslchn/library-inventory-backend/internal/domain"
)

// BookRepository defines the interface for book repository operations
type BookRepository interface {
	Create(ctx context.Context, book *domain.Book) error
	GetByID(ctx context.Context, id uint) (*domain.Book, error)
	GetAll(ctx context.Context) ([]domain.Book, error)
	Update(ctx context.Context, book *domain.Book) error
	Delete(ctx context.Context, id uint) error
}

// LoanTransactionRepository defines the interface for loan transaction repository operations
type LoanTransactionRepository interface {
	Create(ctx context.Context, transaction *domain.LoanTransaction) error
	GetByID(ctx context.Context, id uint) (*domain.LoanTransaction, error)
	GetAll(ctx context.Context) ([]domain.LoanTransaction, error)
	GetByBookID(ctx context.Context, bookID uint) ([]domain.LoanTransaction, error)
	Update(ctx context.Context, transaction *domain.LoanTransaction) error
	Delete(ctx context.Context, id uint) error
}
