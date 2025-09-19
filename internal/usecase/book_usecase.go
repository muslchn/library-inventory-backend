package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/repository"
)

// BookUseCase handles business logic for book operations
type BookUseCase struct {
	bookRepo repository.BookRepository
}

// NewBookUseCase creates a new instance of BookUseCase
func NewBookUseCase(bookRepo repository.BookRepository) *BookUseCase {
	return &BookUseCase{
		bookRepo: bookRepo,
	}
}

// CreateBook creates a new book
func (uc *BookUseCase) CreateBook(ctx context.Context, req domain.BookRequest) (*domain.BookResponse, error) {
	// Validate business rules
	if req.TahunPenerbitan > time.Now().Year() {
		return nil, fmt.Errorf("tahun penerbitan tidak boleh lebih dari tahun sekarang")
	}

	book := &domain.Book{
		JudulBuku:       req.JudulBuku,
		TahunPenerbitan: req.TahunPenerbitan,
		NamaPengarang:   req.NamaPengarang,
	}

	err := uc.bookRepo.Create(ctx, book)
	if err != nil {
		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	return &domain.BookResponse{
		ID:              book.ID,
		JudulBuku:       book.JudulBuku,
		TahunPenerbitan: book.TahunPenerbitan,
		NamaPengarang:   book.NamaPengarang,
		CreatedAt:       book.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       book.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// GetBookByID retrieves a book by its ID
func (uc *BookUseCase) GetBookByID(ctx context.Context, id uint) (*domain.BookResponse, error) {
	book, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	return &domain.BookResponse{
		ID:              book.ID,
		JudulBuku:       book.JudulBuku,
		TahunPenerbitan: book.TahunPenerbitan,
		NamaPengarang:   book.NamaPengarang,
		CreatedAt:       book.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       book.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// GetAllBooks retrieves all books
func (uc *BookUseCase) GetAllBooks(ctx context.Context) ([]domain.BookResponse, error) {
	books, err := uc.bookRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve books: %w", err)
	}

	var responses []domain.BookResponse
	for _, book := range books {
		responses = append(responses, domain.BookResponse{
			ID:              book.ID,
			JudulBuku:       book.JudulBuku,
			TahunPenerbitan: book.TahunPenerbitan,
			NamaPengarang:   book.NamaPengarang,
			CreatedAt:       book.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       book.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, nil
}

// UpdateBook updates an existing book
func (uc *BookUseCase) UpdateBook(ctx context.Context, id uint, req domain.BookRequest) (*domain.BookResponse, error) {
	// Validate business rules
	if req.TahunPenerbitan > time.Now().Year() {
		return nil, fmt.Errorf("tahun penerbitan tidak boleh lebih dari tahun sekarang")
	}

	// Check if book exists
	existingBook, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	// Update fields
	existingBook.JudulBuku = req.JudulBuku
	existingBook.TahunPenerbitan = req.TahunPenerbitan
	existingBook.NamaPengarang = req.NamaPengarang

	err = uc.bookRepo.Update(ctx, existingBook)
	if err != nil {
		return nil, fmt.Errorf("failed to update book: %w", err)
	}

	return &domain.BookResponse{
		ID:              existingBook.ID,
		JudulBuku:       existingBook.JudulBuku,
		TahunPenerbitan: existingBook.TahunPenerbitan,
		NamaPengarang:   existingBook.NamaPengarang,
		CreatedAt:       existingBook.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       existingBook.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// DeleteBook deletes a book
func (uc *BookUseCase) DeleteBook(ctx context.Context, id uint) error {
	// Check if book exists
	_, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("book not found: %w", err)
	}

	err = uc.bookRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete book: %w", err)
	}

	return nil
}
