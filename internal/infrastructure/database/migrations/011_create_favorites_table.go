package migrations

const CreateFavoritesTable = `
CREATE TABLE IF NOT EXISTS favorites (
	user_id CHAR(36) NOT NULL,
	book_id CHAR(36) NOT NULL,
	added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	note VARCHAR(500),
	PRIMARY KEY (user_id, book_id),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
