# 📚 Library Inventory Backend

[![Go Version](https://img.shields.io/badge/Go-1.22.3-blue.svg)](https://golang.org)
[![Fiber](https://img.shields.io/badge/Fiber-v2.52.9-00ADD8.svg)](https://gofiber.io)
[![GORM](https://img.shields.io/badge/GORM-v1.31.0-red.svg)](https://gorm.io)
[![MariaDB](https://img.shields.io/badge/MariaDB-10.11-brown.svg)](https://mariadb.org)
[![License](https://img.shields.io/badge/License-Educational-green.svg)](#-license)

A robust library inventory management system backend built with **Go**, **Fiber**, **GORM**, and **MariaDB** following ## 📝 License

This project is created for **educational purposes** as part of a programming assignment.

## 📚 Educational Use

- ✅ Perfect for learning **Go backend development**
- ✅ Demonstrates **Clean Architecture** principles  
- ✅ Shows **REST API** best practices
- ✅ Illustrates **database integration** with GORM
- ✅ Example of **business logic implementation**

### 🎓 Learning Objectives

Students and developers can learn:

- **Clean Architecture** implementation in Go
- **RESTful API** design and development
- **Database** modeling and relationships
- **Error handling** and validation strategies
- **Dependency injection** patterns
- **HTTP middleware** usage
- **Environment configuration** management

---

## 🏆 Project Status

✅ **COMPLETED** - All requirements successfully implemented

| Feature | Status | Notes |
|---------|---------|-------|
| Book CRUD Operations | ✅ Complete | Create, Read, Update, Delete |
| Loan Transaction Management | ✅ Complete | Create, Read with auto-calculations |
| Clean Architecture | ✅ Complete | Proper layer separation |
| Database Integration | ✅ Complete | MariaDB with GORM |
| RESTful API | ✅ Complete | All endpoints functional |
| Data Validation | ✅ Complete | Comprehensive validation |
| Demo Application | ✅ Complete | Full functionality showcase |
| Documentation | ✅ Complete | Comprehensive README |

## 🚀 Built with Modern Technology

### Built with ❤️ using Go, Fiber, GORM, and MariaDB

---

### 📞 Contact & Support

For questions about this educational project:

- 📧 Create an issue in the repository
- 📖 Review the comprehensive documentation above
- 🔍 Check the demo application for usage examples
- 💡 Explore the Clean Architecture implementation

Happy Coding! 🚀

## 🎯 Overview

This Library Inventory Backend is a modern Go application built with **Clean Architecture** principles. This system provides comprehensive book management and loan tracking capabilities with RESTful APIs.

This backend application is designed to manage library inventories and monitor book borrowing activities. It provides a clean, scalable architecture that separates business logic from infrastructure concerns, making it maintainable and testable.

This system demonstrates modern Go development practices including Clean Architecture, RESTful API design, and database integration patterns.

## ✨ Features

- 📖 **Book Management**: Complete CRUD operations for library books
- 📋 **Loan Transaction Management**: Create and track book borrowing activities
- 🏗️ **Clean Architecture**: Well-organized codebase with clear separation of concerns
- 🌐 **RESTful API**: Comprehensive REST endpoints with proper HTTP methods
- 🗃️ **Database Integration**: MariaDB with GORM ORM for efficient data management
- 🔄 **Auto Migration**: Database schema automatically created and maintained
- 🎲 **Dummy Data Seeder**: Pre-loaded sample data for testing and demonstration
- ⚡ **High Performance**: Built with Fiber for fast HTTP handling
- 🔐 **Data Validation**: Comprehensive input validation and error handling
- 📅 **Auto Date Calculation**: Automatic return date calculation (loan date + 7 days)
- 🗑️ **Soft Deletes**: Non-destructive data removal with GORM soft deletes
- 📊 **Relationship Management**: Proper foreign key relationships between entities

## 🛠️ Tech Stack

| Technology | Version | Purpose |
|------------|---------|---------|
| **Go** | v1.22.3 | Backend programming language |
| **Fiber** | v2.52.9 | High-performance HTTP web framework |
| **GORM** | v1.31.0 | Object-Relational Mapping (ORM) |
| **MariaDB** | 10.11+ | Relational database management |
| **godotenv** | v1.5.1 | Environment variable management |

### Additional Dependencies

- `mysql driver` - Database connectivity
- `uuid` - Unique identifier generation
- `cors` - Cross-Origin Resource Sharing middleware
- `logger` - HTTP request logging middleware
- `recover` - Panic recovery middleware

## 📁 Project Structure

```text
library-inventory-backend/
├── 📁 cmd/                    # Application entry points
│   ├── 🚀 main.go            # Main application server
│   └── 📁 demo/
│       └── 🎯 main.go        # Demo with data seeding
├── 📁 internal/              # Private application code
│   ├── 📁 domain/            # Business entities & DTOs
│   │   ├── 📖 book.go        # Book entity & types
│   │   └── 📋 loan_transaction.go # Loan transaction entity
│   ├── 📁 handler/           # HTTP handlers (controllers)
│   │   ├── 📖 book_handler.go
│   │   ├── 📋 loan_transaction_handler.go
│   │   └── 📄 response.go    # Response utilities
│   ├── 📁 infrastructure/    # External services
│   │   └── 🗃️ database.go    # Database configuration
│   ├── 📁 repository/        # Data access layer
│   │   ├── 📖 book_repository.go
│   │   ├── 📋 loan_transaction_repository.go
│   │   └── 🔌 interfaces.go  # Repository interfaces
│   └── 📁 usecase/          # Business logic layer
│       ├── 📖 book_usecase.go
│       └── 📋 loan_transaction_usecase.go
├── 📁 pkg/                  # Public library code
│   └── 📁 seeder/           # Database seeding utilities
│       └── 🌱 seeder.go     # Dummy data generator
├── ⚙️ .env                  # Environment variables
├── 📋 .env.example          # Environment template
├── 🚫 .gitignore            # Git ignore rules
├── 📦 go.mod                # Go module definition
├── 🔒 go.sum                # Dependencies checksum
└── 📚 README.md             # Project documentation
```

### Architecture Layers

- **🎯 Presentation Layer** (`handlers/`) - HTTP request/response handling
- **💼 Use Case Layer** (`usecase/`) - Business logic and application services  
- **🗃️ Repository Layer** (`repository/`) - Data access and persistence
- **🏗️ Infrastructure Layer** (`infrastructure/`) - External service integrations
- **📋 Domain Layer** (`domain/`) - Business entities and core types

## 🗃️ Database Schema

### 📖 Books Table

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | `bigint unsigned` | PRIMARY KEY, AUTO_INCREMENT | Unique book identifier |
| `judul_buku` | `varchar(255)` | NOT NULL | Book title/name |
| `tahun_penerbitan` | `bigint` | NOT NULL | Publication year |
| `nama_pengarang` | `varchar(255)` | NOT NULL | Author/publisher name |
| `created_at` | `datetime(3)` | NULL | Record creation timestamp |
| `updated_at` | `datetime(3)` | NULL | Last update timestamp |
| `deleted_at` | `datetime(3)` | NULL, INDEX | Soft delete timestamp |

### 📋 Loan Transactions Table

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | `bigint unsigned` | PRIMARY KEY, AUTO_INCREMENT | Unique transaction identifier |
| `tanggal_peminjaman` | `datetime(3)` | NOT NULL | Loan/borrowing date |
| `tanggal_pengembalian` | `datetime(3)` | NOT NULL | Return date (auto: loan + 7 days) |
| `nama_peminjam` | `varchar(255)` | NOT NULL | Borrower's name |
| `book_id` | `bigint unsigned` | NOT NULL, FOREIGN KEY | Reference to books.id |
| `created_at` | `datetime(3)` | NULL | Record creation timestamp |
| `updated_at` | `datetime(3)` | NULL | Last update timestamp |
| `deleted_at` | `datetime(3)` | NULL, INDEX | Soft delete timestamp |

### 🔗 Relationships

- **One-to-Many**: Books → Loan Transactions
  - One book can have multiple loan transactions
  - Foreign key: `loan_transactions.book_id` → `books.id`
  - Constraint: `fk_books_loan_transactions`

## 🚀 Quick Start

### Prerequisites

- **Go** 1.22.3 or higher
- **MariaDB** 10.11 or **MySQL** 8.0+
- **Git** for version control

### 📥 Installation

1. **Clone the repository**

   ```bash
   git clone https://github.com/muslchn/library-inventory-backend.git
   cd library-inventory-backend
   ```

2. **Install Go dependencies**

   ```bash
   go mod download
   go mod tidy
   ```

3. **Setup environment configuration**

   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

4. **Create MariaDB database**

   ```sql
   CREATE DATABASE IF NOT EXISTS library_inventory;
   ```

   Or using command line:

   ```bash
   mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS library_inventory;"
   ```

5. **🎯 Run demo with sample data** (Recommended first run)

   ```bash
   go run cmd/demo/main.go
   ```

6. **🚀 Start the API server**

   ```bash
   go run cmd/main.go
   ```

   Server will start at: `http://localhost:8080`

### 🔧 Configuration

Edit `.env` file with your settings:

```env
# Database Configuration
DB_HOST=localhost          # Database host
DB_PORT=3306              # Database port  
DB_USERNAME=root          # Database username
DB_PASSWORD=your_password # Database password
DB_DATABASE=library_inventory # Database name

# Server Configuration  
PORT=8080                 # HTTP server port
```

## 🌐 API Documentation

### Base URL

```text
http://localhost:8080
```

### 📖 Books Endpoints

| Method | Endpoint | Description | Status |
|--------|----------|-------------|---------|
| `POST` | `/api/books` | Create a new book | ✅ |
| `GET` | `/api/books` | Get all books | ✅ |
| `GET` | `/api/books/:id` | Get book by ID | ✅ |
| `PUT` | `/api/books/:id` | Update book by ID | ✅ |
| `DELETE` | `/api/books/:id` | Delete book by ID | ✅ |
| `GET` | `/api/books/:bookId/loan-transactions` | Get loan transactions for a book | ✅ |

### 📋 Loan Transactions Endpoints

| Method | Endpoint | Description | Status |
|--------|----------|-------------|---------|
| `POST` | `/api/loan-transactions` | Create a new loan transaction | ✅ |
| `GET` | `/api/loan-transactions` | Get all loan transactions | ✅ |
| `GET` | `/api/loan-transactions/:id` | Get loan transaction by ID | ✅ |

### 🩺 System Endpoints

| Method | Endpoint | Description | Status |
|--------|----------|-------------|---------|
| `GET` | `/health` | Application health check | ✅ |

## 💡 API Usage Examples

### 📖 Book Operations

#### Create a Book

```bash
curl -X POST http://localhost:8080/api/books \
  -H "Content-Type: application/json" \
  -d '{
    "judul_buku": "Advanced Go Programming",
    "tahun_penerbitan": 2024,
    "nama_pengarang": "Tech Expert"
  }'
```

**Response:**

```json
{
  "success": true,
  "message": "Book created successfully",
  "data": {
    "id": 7,
    "judul_buku": "Advanced Go Programming",
    "tahun_penerbitan": 2024,
    "nama_pengarang": "Tech Expert",
    "created_at": "2025-09-19 22:29:39",
    "updated_at": "2025-09-19 22:29:39"
  }
}
```

#### Get All Books

```bash
curl http://localhost:8080/api/books
```

#### Get Book by ID

```bash
curl http://localhost:8080/api/books/1
```

#### Update a Book

```bash
curl -X PUT http://localhost:8080/api/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "judul_buku": "Updated Book Title",
    "tahun_penerbitan": 2024,
    "nama_pengarang": "Updated Author"
  }'
```

#### Delete a Book

```bash
curl -X DELETE http://localhost:8080/api/books/1
```

### 📋 Loan Transaction Operations

#### Create a Loan Transaction

```bash
curl -X POST http://localhost:8080/api/loan-transactions \
  -H "Content-Type: application/json" \
  -d '{
    "tanggal_peminjaman": "2025-09-19",
    "nama_peminjam": "Jane Smith",
    "book_id": 1
  }'
```

**Response:**

```json
{
  "success": true,
  "message": "Loan transaction created successfully",
  "data": {
    "id": 8,
    "tanggal_peminjaman": "2025-09-19",
    "tanggal_pengembalian": "2025-09-26",
    "nama_peminjam": "Jane Smith",
    "book_id": 1,
    "book": {
      "id": 1,
      "judul_buku": "Pemrograman Go untuk Pemula",
      "tahun_penerbitan": 2023,
      "nama_pengarang": "Ahmad Wijaya"
    }
  }
}
```

#### Get All Loan Transactions

```bash
curl http://localhost:8080/api/loan-transactions
```

#### Get Loan Transaction by ID

```bash
curl http://localhost:8080/api/loan-transactions/1
```

#### Get Loan Transactions by Book ID

```bash
curl http://localhost:8080/api/books/1/loan-transactions
```

### 🩺 Health Check

```bash
curl http://localhost:8080/health
```

**Response:**

```json
{
  "status": "ok",
  "message": "Library Inventory Backend is running"
}
```

## ⚡ Business Logic & Rules

### 📖 Book Validation Rules

| Rule | Description | Error Response |
|------|-------------|----------------|
| **Title Required** | Book title cannot be empty | `400: Judul buku is required` |
| **Author Required** | Author name cannot be empty | `400: Nama pengarang is required` |
| **Valid Year** | Publication year must be positive | `400: Tahun penerbitan must be a positive number` |
| **Future Year Check** | Publication year cannot be in the future | `400: Tahun penerbitan tidak boleh lebih dari tahun sekarang` |
| **Length Limits** | Title and author max 255 characters | Enforced by database constraints |

### 📋 Loan Transaction Rules

| Rule | Description | Implementation |
|------|-------------|----------------|
| **Borrower Required** | Borrower name cannot be empty | Validated in handler |
| **Book Must Exist** | Referenced book ID must exist in database | Foreign key constraint + validation |
| **Valid Loan Date** | Loan date cannot be in the future | Business logic validation |
| **Auto Return Date** | Return date = loan date + 7 days | Automatically calculated |
| **Date Format** | Dates must be in YYYY-MM-DD format | JSON parsing validation |

### 🔄 Automatic Operations

- **Return Date Calculation**: Automatically sets return date to 7 days after loan date
- **Timestamps**: Auto-managed `created_at` and `updated_at` fields
- **Soft Deletes**: Records are marked as deleted, not physically removed
- **Database Migrations**: Schema automatically created and updated

## 🏗️ Architecture & Development

### Clean Architecture Principles

The application strictly follows **Clean Architecture** principles with clear layer separation:

```text
🎯 Handlers (Presentation) → 💼 Use Cases (Business) → 🗃️ Repository (Data) → 🏗️ Infrastructure
```

| Layer | Responsibility | Dependencies |
|-------|----------------|--------------|
| **🎯 Handler Layer** | HTTP request/response handling, input validation | Use Cases only |
| **💼 Use Case Layer** | Business logic, application services, orchestration | Repository interfaces |
| **🗃️ Repository Layer** | Data access, database operations, data mapping | Infrastructure |
| **🏗️ Infrastructure Layer** | Database connections, external services | None (frameworks) |
| **📋 Domain Layer** | Business entities, value objects, interfaces | None (pure Go) |

### 🔧 Development Guidelines

#### Adding New Features

1. **Define Domain Entity** (`internal/domain/`)
2. **Create Repository Interface** (`internal/repository/interfaces.go`)
3. **Implement Repository** (`internal/repository/`)
4. **Create Use Case** (`internal/usecase/`)
5. **Add HTTP Handler** (`internal/handler/`)
6. **Register Routes** (`cmd/main.go`)

#### Code Quality Standards

- ✅ **Error Handling**: Comprehensive error responses with proper HTTP status codes
- ✅ **Input Validation**: Request validation at handler level
- ✅ **Business Validation**: Domain rules enforced in use case layer
- ✅ **Dependency Injection**: Clean dependency management
- ✅ **Interface Segregation**: Small, focused interfaces
- ✅ **Single Responsibility**: Each layer has one clear purpose

### 🧪 Testing Strategy

```bash
# Run tests (when implemented)
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### 🔍 Performance Considerations

- **Database Connection Pooling**: Configured for optimal performance
- **GORM Query Optimization**: Preloading relationships to avoid N+1 queries
- **Fiber Performance**: High-performance HTTP handling
- **Middleware Pipeline**: Efficient request processing with logging and recovery

## 🌱 Demo Features

The demo application (`cmd/demo/main.go`) provides a comprehensive showcase of system capabilities:

### 🎯 Demo Workflow

1. **🔧 System Initialization**
   - Database connection and health check
   - Automatic schema migration
   - Connection pool configuration

2. **🌱 Data Seeding**
   - 5 sample books with Indonesian titles
   - 6 loan transactions with realistic dates
   - Proper foreign key relationships

3. **📖 Book Operations Demo**
   - Retrieve all books with formatted output
   - Get individual book details (JSON formatted)
   - Create new book with validation

4. **📋 Loan Transaction Demo**
   - Display all loan transactions with book details
   - Show individual transaction details
   - Create new loan with auto-calculated return date
   - Filter transactions by book ID

### 🎲 Sample Data Generated

**Books:**

- "Pemrograman Go untuk Pemula" (2023) - Ahmad Wijaya
- "Belajar Database MySQL" (2022) - Siti Nurhaliza  
- "Clean Architecture dalam Go" (2024) - Budi Santoso
- "Microservices dengan Fiber" (2023) - Diana Kusuma
- "Algoritma dan Struktur Data" (2021) - Rudi Hartono

**Loan Transactions:**

- Multiple borrowers with different dates
- Realistic return date calculations
- Proper book-transaction relationships

### 🚀 Running the Demo

```bash
# Run complete demo with sample data
go run cmd/demo/main.go

# Expected output: Detailed logs showing all operations
# Database operations, business logic, and formatted results
```

The demo is perfect for:

- ✅ **Understanding system architecture**
- ✅ **Testing all API functionality**  
- ✅ **Validating business rules**
- ✅ **Demonstrating Clean Architecture**
- ✅ **Learning Go best practices**

## 🚀 Production Deployment

### 📋 Pre-deployment Checklist

- [ ] Environment variables configured
- [ ] Database credentials secured  
- [ ] SSL/TLS certificates ready (if needed)
- [ ] Firewall rules configured
- [ ] Monitoring and logging setup
- [ ] Backup strategy implemented

### 🐳 Docker Deployment (Optional)

Create `Dockerfile`:

```dockerfile
FROM golang:1.22.3-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]
```

### 🔧 Environment Variables (Production)

```env
# Database Configuration (Production)
DB_HOST=your-production-db-host
DB_PORT=3306
DB_USERNAME=your-db-user
DB_PASSWORD=your-secure-password
DB_DATABASE=library_inventory

# Server Configuration
PORT=8080

# Optional: Add more production configs
LOG_LEVEL=info
DB_MAX_CONNECTIONS=100
DB_MAX_IDLE_CONNECTIONS=10
```

## 🤝 Contributing

### Development Setup

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature-name`
3. Make your changes following the coding standards
4. Test your changes thoroughly
5. Commit with descriptive messages
6. Push to your fork and create a Pull Request

### Coding Standards

- Follow Go conventions and best practices
- Maintain Clean Architecture principles
- Add appropriate error handling
- Include comprehensive validation
- Document complex business logic
- Update README for new features

## 📝 License

This project is created for educational purposes as part of a programming assignment.
