package migrations

const CreateNotificationsTable = `
CREATE TABLE IF NOT EXISTS notifications (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36) NOT NULL,
	type VARCHAR(100) NOT NULL,
	title VARCHAR(255) NOT NULL,
	body TEXT,
	data JSON,
	is_read BOOLEAN DEFAULT FALSE,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_user_id (user_id),
	INDEX idx_is_read (is_read),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
