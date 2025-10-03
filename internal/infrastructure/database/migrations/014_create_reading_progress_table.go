package migrations

const CreateReadingProgressTable = `
CREATE TABLE IF NOT EXISTS reading_progress (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36) NOT NULL,
	book_id CHAR(36) NOT NULL,
	book_format_id CHAR(36),
	progress_percent DECIMAL(5,2) DEFAULT 0.0,
	current_page INT,
	position_seconds INT,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_user_id (user_id),
	INDEX idx_book_id (book_id),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
	FOREIGN KEY (book_format_id) REFERENCES book_formats(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
