package migrations

const CreateReviewsTable = `
CREATE TABLE IF NOT EXISTS reviews (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36) NOT NULL,
	book_id CHAR(36) NOT NULL,
	rating INT NOT NULL,
	title VARCHAR(255),
	body TEXT,
	is_spoiler BOOLEAN DEFAULT FALSE,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_book_id (book_id),
	INDEX idx_user_id (user_id),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
