package migrations

const CreateUserLibraryTable = `
CREATE TABLE IF NOT EXISTS user_library (
	user_id CHAR(36) NOT NULL,
	book_id CHAR(36) NOT NULL,
	acquired_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	source VARCHAR(100),
	license_data JSON,
	PRIMARY KEY (user_id, book_id),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
