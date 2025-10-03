package migrations

const CreateDownloadsTable = `
CREATE TABLE IF NOT EXISTS downloads (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36),
	book_format_id CHAR(36) NOT NULL,
	ip_address VARCHAR(100),
	user_agent VARCHAR(1000),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_user_id (user_id),
	INDEX idx_book_format_id (book_format_id),
	INDEX idx_created_at (created_at),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
	FOREIGN KEY (book_format_id) REFERENCES book_formats(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
