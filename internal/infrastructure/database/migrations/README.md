# Database Migrations

This directory contains all database migrations for the Library Application.

## Structure

Each migration is stored in a separate file, following the naming convention:
```
XXX_create_table_name_table.go
```

Where `XXX` is a sequential number (001, 002, 003, etc.)

## Migration Files

1. `001_create_user_profiles_table.go` - User profile information
2. `002_create_notifications_table.go` - User notifications
3. `003_create_authors_table.go` - Book authors
4. `004_create_books_table.go` - Books catalog
5. `005_create_book_authors_table.go` - Many-to-many relationship between books and authors
6. `006_create_categories_table.go` - Book categories
7. `007_create_book_categories_table.go` - Many-to-many relationship between books and categories
8. `008_create_book_formats_table.go` - Different formats of books (PDF, EPUB, etc.)
9. `009_create_audiobooks_table.go` - Audiobook-specific information
10. `010_create_reviews_table.go` - Book reviews by users
11. `011_create_favorites_table.go` - User's favorite books
12. `012_create_downloads_table.go` - Download tracking
13. `013_create_user_library_table.go` - User's book collection
14. `014_create_reading_progress_table.go` - Reading progress tracking
15. `015_create_recommendations_table.go` - Book recommendations for users
16. `016_create_sessions_table.go` - User session management

## Schema Overview

### Core Entities
- **users** (already exists) - User accounts
- **user_profiles** - Extended user information
- **books** - Book catalog with metadata
- **authors** - Book authors
- **categories** - Book categories/genres

### Relationships
- **book_authors** - Links books to authors (many-to-many)
- **book_categories** - Links books to categories (many-to-many)

### Media & Formats
- **book_formats** - Different formats (PDF, EPUB, MOBI, etc.)
- **audiobooks** - Audiobook-specific data

### User Interactions
- **reviews** - User reviews and ratings
- **favorites** - User's favorite books
- **user_library** - Books owned/acquired by users
- **reading_progress** - Track reading position
- **downloads** - Download history and analytics

### System
- **notifications** - User notifications
- **recommendations** - Personalized book recommendations
- **sessions** - Authentication sessions

## Data Types Mapping

### MySQL → Go
- `CHAR(36)` → `string` (UUID)
- `VARCHAR(n)` → `string`
- `TEXT` → `string`
- `INT` → `int`
- `BIGINT` → `int64`
- `DECIMAL(m,n)` → `float64` or `github.com/shopspring/decimal.Decimal`
- `DATETIME` → `time.Time`
- `BOOLEAN` → `bool`
- `JSON` → `json.RawMessage` or `map[string]interface{}`
- `DATE` → `time.Time`

## Foreign Key Relationships

All foreign keys are defined with appropriate `ON DELETE` actions:
- `CASCADE` - Automatically delete related records
- `SET NULL` - Set to NULL when parent is deleted

## Usage

Migrations are automatically executed when the database connection is initialized in `mysql.go`.

The `migrations.RunAll()` function executes all migrations in order.

## Adding New Migrations

To add a new migration:

1. Create a new file: `0XX_migration_name.go`
2. Define the SQL constant: `const CreateTableName = ...`
3. Add the migration to the `GetAllMigrations()` function in `migrations.go`

## Notes

- All tables use `InnoDB` engine for transaction support
- Character set: `utf8mb4` with `utf8mb4_unicode_ci` collation
- UUIDs are stored as `CHAR(36)` for better compatibility
- The existing `users` table uses `BIGINT` for `id`, while new tables use `CHAR(36)` (UUID)
- Indexes are created on frequently queried columns
