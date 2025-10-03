package migrations

const CreateBookCategoriesTable = `
CREATE TABLE IF NOT EXISTS book_categories (
	book_id CHAR(36) NOT NULL,
	category_id INT NOT NULL,
	PRIMARY KEY (book_id, category_id),
	FOREIGN KEY (book_id) REFERENCES books(id) ON DELETE CASCADE,
	FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
