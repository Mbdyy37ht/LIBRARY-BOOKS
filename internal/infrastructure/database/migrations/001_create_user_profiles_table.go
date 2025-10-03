package migrations

const CreateUserProfilesTable = `
CREATE TABLE IF NOT EXISTS user_profiles (
	user_id CHAR(36) PRIMARY KEY,
	bio TEXT,
	avatar_url VARCHAR(1000),
	location VARCHAR(200),
	website VARCHAR(500),
	preferences JSON,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`
