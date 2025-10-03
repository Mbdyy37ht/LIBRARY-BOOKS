package migrations

const CreateBookFormatsTable = `
CREATE TABLE IF NOT EXISTS book_formats (
	id CHAR(36) PRIMARY KEY,
	book_id CHAR(36) NOT NULL,
	format VARCHAR(50) NOT NULL,
	file_url VARCHAR(2000) NOT NULL,
	file_size_bytes BIGINT,
	duration_seconds INT,
	uploaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_book_id (book_id),
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
