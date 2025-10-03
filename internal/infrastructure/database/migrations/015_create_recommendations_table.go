package migrations

const CreateRecommendationsTable = `
CREATE TABLE IF NOT EXISTS recommendations (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36) NOT NULL,
	book_id CHAR(36) NOT NULL,
	score DECIMAL(6,4),
	reason VARCHAR(500),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	source VARCHAR(100),
	INDEX idx_user_id (user_id),
	INDEX idx_score (score),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
