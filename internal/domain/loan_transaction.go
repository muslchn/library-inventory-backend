package domain

import (
	"time"

	"gorm.io/gorm"
)

// LoanTransaction represents a loan transaction entity in the library system
type LoanTransaction struct {
	ID                  uint           `json:"id" gorm:"primaryKey"`
	TanggalPeminjaman   time.Time      `json:"tanggal_peminjaman" gorm:"column:tanggal_peminjaman;not null"`
	TanggalPengembalian time.Time      `json:"tanggal_pengembalian" gorm:"column:tanggal_pengembalian;not null"`
	NamaPeminjam        string         `json:"nama_peminjam" gorm:"column:nama_peminjam;not null;size:255"`
	BookID              uint           `json:"book_id" gorm:"column:book_id;not null"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relationship
	Book Book `json:"book,omitempty" gorm:"foreignKey:BookID"`
}

// TableName returns the table name for the LoanTransaction entity
func (LoanTransaction) TableName() string {
	return "loan_transactions"
}

// LoanTransactionRequest represents the request payload for creating a loan transaction
type LoanTransactionRequest struct {
	TanggalPeminjaman time.Time `json:"tanggal_peminjaman" validate:"required"`
	NamaPeminjam      string    `json:"nama_peminjam" validate:"required,min=1,max=255"`
	BookID            uint      `json:"book_id" validate:"required,min=1"`
}

// LoanTransactionResponse represents the response payload for loan transaction operations
type LoanTransactionResponse struct {
	ID                  uint         `json:"id"`
	TanggalPeminjaman   string       `json:"tanggal_peminjaman"`
	TanggalPengembalian string       `json:"tanggal_pengembalian"`
	NamaPeminjam        string       `json:"nama_peminjam"`
	BookID              uint         `json:"book_id"`
	Book                BookResponse `json:"book,omitempty"`
	CreatedAt           string       `json:"created_at"`
	UpdatedAt           string       `json:"updated_at"`
}

// CalculateReturnDate calculates the return date (7 days after loan date)
func (lt *LoanTransaction) CalculateReturnDate() {
	lt.TanggalPengembalian = lt.TanggalPeminjaman.AddDate(0, 0, 7)
}
