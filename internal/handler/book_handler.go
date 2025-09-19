package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/usecase"
)

// BookHandler handles HTTP requests for book operations
type BookHandler struct {
	bookUseCase *usecase.BookUseCase
}

// NewBookHandler creates a new instance of BookHandler
func NewBookHandler(bookUseCase *usecase.BookUseCase) *BookHandler {
	return &BookHandler{
		bookUseCase: bookUseCase,
	}
}

// CreateBook handles POST /api/books
func (h *BookHandler) CreateBook(c *fiber.Ctx) error {
	var req domain.BookRequest

	if err := c.BodyParser(&req); err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	// Basic validation
	if req.JudulBuku == "" {
		return ErrorResponse(c, fiber.StatusBadRequest, "Judul buku is required", nil)
	}
	if req.NamaPengarang == "" {
		return ErrorResponse(c, fiber.StatusBadRequest, "Nama pengarang is required", nil)
	}
	if req.TahunPenerbitan <= 0 {
		return ErrorResponse(c, fiber.StatusBadRequest, "Tahun penerbitan must be a positive number", nil)
	}

	book, err := h.bookUseCase.CreateBook(c.Context(), req)
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create book", err)
	}

	return SuccessResponse(c, "Book created successfully", book)
}

// GetBookByID handles GET /api/books/:id
func (h *BookHandler) GetBookByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid book ID", err)
	}

	book, err := h.bookUseCase.GetBookByID(c.Context(), uint(id))
	if err != nil {
		return ErrorResponse(c, fiber.StatusNotFound, "Book not found", err)
	}

	return SuccessResponse(c, "Book retrieved successfully", book)
}

// GetAllBooks handles GET /api/books
func (h *BookHandler) GetAllBooks(c *fiber.Ctx) error {
	books, err := h.bookUseCase.GetAllBooks(c.Context())
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to retrieve books", err)
	}

	return SuccessResponse(c, "Books retrieved successfully", books)
}

// UpdateBook handles PUT /api/books/:id
func (h *BookHandler) UpdateBook(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid book ID", err)
	}

	var req domain.BookRequest
	if err := c.BodyParser(&req); err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	// Basic validation
	if req.JudulBuku == "" {
		return ErrorResponse(c, fiber.StatusBadRequest, "Judul buku is required", nil)
	}
	if req.NamaPengarang == "" {
		return ErrorResponse(c, fiber.StatusBadRequest, "Nama pengarang is required", nil)
	}
	if req.TahunPenerbitan <= 0 {
		return ErrorResponse(c, fiber.StatusBadRequest, "Tahun penerbitan must be a positive number", nil)
	}

	book, err := h.bookUseCase.UpdateBook(c.Context(), uint(id), req)
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update book", err)
	}

	return SuccessResponse(c, "Book updated successfully", book)
}

// DeleteBook handles DELETE /api/books/:id
func (h *BookHandler) DeleteBook(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid book ID", err)
	}

	err = h.bookUseCase.DeleteBook(c.Context(), uint(id))
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete book", err)
	}

	return SuccessResponse(c, "Book deleted successfully", nil)
}
