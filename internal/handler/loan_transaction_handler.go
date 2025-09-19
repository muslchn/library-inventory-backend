package handler

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/muslchn/library-inventory-backend/internal/domain"
	"github.com/muslchn/library-inventory-backend/internal/usecase"
)

// LoanTransactionHandler handles HTTP requests for loan transaction operations
type LoanTransactionHandler struct {
	loanUseCase *usecase.LoanTransactionUseCase
}

// NewLoanTransactionHandler creates a new instance of LoanTransactionHandler
func NewLoanTransactionHandler(loanUseCase *usecase.LoanTransactionUseCase) *LoanTransactionHandler {
	return &LoanTransactionHandler{
		loanUseCase: loanUseCase,
	}
}

// CreateLoanTransactionRequest represents the request for creating loan transaction
type CreateLoanTransactionRequest struct {
	TanggalPeminjaman string `json:"tanggal_peminjaman" validate:"required"`
	NamaPeminjam      string `json:"nama_peminjam" validate:"required,min=1,max=255"`
	BookID            uint   `json:"book_id" validate:"required,min=1"`
}

// CreateLoanTransaction handles POST /api/loan-transactions
func (h *LoanTransactionHandler) CreateLoanTransaction(c *fiber.Ctx) error {
	var req CreateLoanTransactionRequest

	if err := c.BodyParser(&req); err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	// Basic validation
	if req.NamaPeminjam == "" {
		return ErrorResponse(c, fiber.StatusBadRequest, "Nama peminjam is required", nil)
	}
	if req.BookID == 0 {
		return ErrorResponse(c, fiber.StatusBadRequest, "Book ID is required", nil)
	}

	// Parse date
	tanggalPeminjaman, err := time.Parse("2006-01-02", req.TanggalPeminjaman)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid date format. Use YYYY-MM-DD", err)
	}

	loanReq := domain.LoanTransactionRequest{
		TanggalPeminjaman: tanggalPeminjaman,
		NamaPeminjam:      req.NamaPeminjam,
		BookID:            req.BookID,
	}

	transaction, err := h.loanUseCase.CreateLoanTransaction(c.Context(), loanReq)
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create loan transaction", err)
	}

	return SuccessResponse(c, "Loan transaction created successfully", transaction)
}

// GetLoanTransactionByID handles GET /api/loan-transactions/:id
func (h *LoanTransactionHandler) GetLoanTransactionByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid loan transaction ID", err)
	}

	transaction, err := h.loanUseCase.GetLoanTransactionByID(c.Context(), uint(id))
	if err != nil {
		return ErrorResponse(c, fiber.StatusNotFound, "Loan transaction not found", err)
	}

	return SuccessResponse(c, "Loan transaction retrieved successfully", transaction)
}

// GetAllLoanTransactions handles GET /api/loan-transactions
func (h *LoanTransactionHandler) GetAllLoanTransactions(c *fiber.Ctx) error {
	transactions, err := h.loanUseCase.GetAllLoanTransactions(c.Context())
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to retrieve loan transactions", err)
	}

	return SuccessResponse(c, "Loan transactions retrieved successfully", transactions)
}

// GetLoanTransactionsByBookID handles GET /api/books/:bookId/loan-transactions
func (h *LoanTransactionHandler) GetLoanTransactionsByBookID(c *fiber.Ctx) error {
	bookIDParam := c.Params("bookId")
	bookID, err := strconv.ParseUint(bookIDParam, 10, 32)
	if err != nil {
		return ErrorResponse(c, fiber.StatusBadRequest, "Invalid book ID", err)
	}

	transactions, err := h.loanUseCase.GetLoanTransactionsByBookID(c.Context(), uint(bookID))
	if err != nil {
		return ErrorResponse(c, fiber.StatusInternalServerError, "Failed to retrieve loan transactions", err)
	}

	return SuccessResponse(c, "Loan transactions retrieved successfully", transactions)
}
