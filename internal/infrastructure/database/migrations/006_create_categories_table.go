package migrations

const CreateCategoriesTable = `
CREATE TABLE IF NOT EXISTS categories (
	id INT AUTO_INCREMENT PRIMARY KEY,
	name VARCHAR(200) UNIQUE NOT NULL,
	slug VARCHAR(200) UNIQUE NOT NULL,
	description TEXT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
