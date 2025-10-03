package migrations

const CreateBooksTable = `
CREATE TABLE IF NOT EXISTS books (
	id CHAR(36) PRIMARY KEY,
	isbn VARCHAR(20) UNIQUE,
	title VARCHAR(1000) NOT NULL,
	subtitle VARCHAR(1000),
	description TEXT,
	publisher VARCHAR(255),
	published_date DATE,
	page_count INT,
	language VARCHAR(20),
	cover_url VARCHAR(1000),
	average_rating DECIMAL(3,2) DEFAULT 0,
	rating_count INT DEFAULT 0,
	review_count INT DEFAULT 0,
	metadata JSON,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME ON UPDATE CURRENT_TIMESTAMP,
	INDEX idx_title (title(255)),
	INDEX idx_isbn (isbn),
	INDEX idx_average_rating (average_rating)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
