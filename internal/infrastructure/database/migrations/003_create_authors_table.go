package migrations

const CreateAuthorsTable = `
CREATE TABLE IF NOT EXISTS authors (
	id CHAR(36) PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	bio TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
