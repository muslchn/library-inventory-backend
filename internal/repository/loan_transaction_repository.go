package repository

import (
	"context"

	"github.com/muslchn/library-inventory-backend/internal/domain"
	"gorm.io/gorm"
)

// loanTransactionRepository implements LoanTransactionRepository interface
type loanTransactionRepository struct {
	db *gorm.DB
}

// NewLoanTransactionRepository creates a new instance of loan transaction repository
func NewLoanTransactionRepository(db *gorm.DB) LoanTransactionRepository {
	return &loanTransactionRepository{
		db: db,
	}
}

// Create creates a new loan transaction in the database
func (r *loanTransactionRepository) Create(ctx context.Context, transaction *domain.LoanTransaction) error {
	// Calculate return date before saving
	transaction.CalculateReturnDate()
	return r.db.WithContext(ctx).Create(transaction).Error
}

// GetByID retrieves a loan transaction by its ID with book information
func (r *loanTransactionRepository) GetByID(ctx context.Context, id uint) (*domain.LoanTransaction, error) {
	var transaction domain.LoanTransaction
	err := r.db.WithContext(ctx).Preload("Book").First(&transaction, id).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetAll retrieves all loan transactions from the database with book information
func (r *loanTransactionRepository) GetAll(ctx context.Context) ([]domain.LoanTransaction, error) {
	var transactions []domain.LoanTransaction
	err := r.db.WithContext(ctx).Preload("Book").Find(&transactions).Error
	return transactions, err
}

// GetByBookID retrieves all loan transactions for a specific book
func (r *loanTransactionRepository) GetByBookID(ctx context.Context, bookID uint) ([]domain.LoanTransaction, error) {
	var transactions []domain.LoanTransaction
	err := r.db.WithContext(ctx).Preload("Book").Where("book_id = ?", bookID).Find(&transactions).Error
	return transactions, err
}

// Update updates an existing loan transaction in the database
func (r *loanTransactionRepository) Update(ctx context.Context, transaction *domain.LoanTransaction) error {
	return r.db.WithContext(ctx).Save(transaction).Error
}

// Delete soft deletes a loan transaction from the database
func (r *loanTransactionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.LoanTransaction{}, id).Error
}
