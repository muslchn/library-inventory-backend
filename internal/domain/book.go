package domain

import (
	"time"

	"gorm.io/gorm"
)

// Book represents a book entity in the library inventory system
type Book struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	JudulBuku       string         `json:"judul_buku" gorm:"column:judul_buku;not null;size:255"`
	TahunPenerbitan int            `json:"tahun_penerbitan" gorm:"column:tahun_penerbitan;not null"`
	NamaPengarang   string         `json:"nama_pengarang" gorm:"column:nama_pengarang;not null;size:255"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relationship
	LoanTransactions []LoanTransaction `json:"loan_transactions,omitempty" gorm:"foreignKey:BookID"`
}

// TableName returns the table name for the Book entity
func (Book) TableName() string {
	return "books"
}

// BookRequest represents the request payload for creating/updating a book
type BookRequest struct {
	JudulBuku       string `json:"judul_buku" validate:"required,min=1,max=255"`
	TahunPenerbitan int    `json:"tahun_penerbitan" validate:"required,min=1000,max=9999"`
	NamaPengarang   string `json:"nama_pengarang" validate:"required,min=1,max=255"`
}

// BookResponse represents the response payload for book operations
type BookResponse struct {
	ID              uint   `json:"id"`
	JudulBuku       string `json:"judul_buku"`
	TahunPenerbitan int    `json:"tahun_penerbitan"`
	NamaPengarang   string `json:"nama_pengarang"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}
