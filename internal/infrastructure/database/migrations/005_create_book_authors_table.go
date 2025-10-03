package migrations

const CreateBookAuthorsTable = `
CREATE TABLE IF NOT EXISTS book_authors (
	book_id CHAR(36) NOT NULL,
	author_id CHAR(36) NOT NULL,
	role VARCHAR(100),
	PRIMARY KEY (book_id, author_id),
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
	FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
