package migrations

const CreateAudiobooksTable = `
CREATE TABLE IF NOT EXISTS audiobooks (
	book_id CHAR(36) PRIMARY KEY,
	narrator VARCHAR(255),
	language VARCHAR(20),
	duration_seconds INT,
	sample_url VARCHAR(2000),
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
