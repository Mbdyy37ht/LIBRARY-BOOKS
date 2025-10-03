package migrations

const CreateSessionsTable = `
CREATE TABLE IF NOT EXISTS sessions (
	id CHAR(36) PRIMARY KEY,
	user_id CHAR(36) NOT NULL,
	refresh_token_hash VARCHAR(255),
	device_info VARCHAR(1000),
	ip_address VARCHAR(100),
	expires_at DATETIME,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_user_id (user_id),
	INDEX idx_expires_at (expires_at),
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
