package migrations

import "database/sql"

// Migration represents a database migration
type Migration struct {
	Name  string
	Query string
}

// GetAllMigrations returns all migrations in order
func GetAllMigrations() []Migration {
	return []Migration{
		{Name: "001_create_user_profiles_table", Query: CreateUserProfilesTable},
		{Name: "002_create_notifications_table", Query: CreateNotificationsTable},
		{Name: "003_create_authors_table", Query: CreateAuthorsTable},
		{Name: "004_create_books_table", Query: CreateBooksTable},
		{Name: "005_create_book_authors_table", Query: CreateBookAuthorsTable},
		{Name: "006_create_categories_table", Query: CreateCategoriesTable},
		{Name: "007_create_book_categories_table", Query: CreateBookCategoriesTable},
		{Name: "008_create_book_formats_table", Query: CreateBookFormatsTable},
		{Name: "009_create_audiobooks_table", Query: CreateAudiobooksTable},
		{Name: "010_create_reviews_table", Query: CreateReviewsTable},
		{Name: "011_create_favorites_table", Query: CreateFavoritesTable},
		{Name: "012_create_downloads_table", Query: CreateDownloadsTable},
		{Name: "013_create_user_library_table", Query: CreateUserLibraryTable},
		{Name: "014_create_reading_progress_table", Query: CreateReadingProgressTable},
		{Name: "015_create_recommendations_table", Query: CreateRecommendationsTable},
		{Name: "016_create_sessions_table", Query: CreateSessionsTable},
	}
}

// RunAll executes all migrations
func RunAll(db *sql.DB) error {
	migrations := GetAllMigrations()
	
	for _, migration := range migrations {
		if _, err := db.Exec(migration.Query); err != nil {
			return err
		}
	}
	
	return nil
}
