package category

import (
	"context"
	"database/sql"
	"errors"

	"github.com/rizkyalamsyah_dev/library-golang/pkg/logger"
	"github.com/sirupsen/logrus"
)

var (
	ErrCategoryNotFound      = errors.New("category not found")
	ErrCategoryNameExists    = errors.New("category name already exists")
	ErrCategorySlugExists    = errors.New("category slug already exists")
	ErrInvalidCategoryData   = errors.New("invalid category data")
)

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) Repository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) Create(ctx context.Context, category *Category) error {
	query := `INSERT INTO categories (name, slug, description) VALUES (?, ?, ?)`
	
	logger.WithFields(logrus.Fields{
		"name": category.Name,
		"slug": category.Slug,
	}).Debug("Creating category")

	result, err := r.db.ExecContext(ctx, query, category.Name, category.Slug, category.Description)
	if err != nil {
		logger.WithError(err).Error("Failed to create category")
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	category.ID = int(id)
	logger.WithFields(logrus.Fields{
		"id":   category.ID,
		"name": category.Name,
	}).Info("Category created successfully")

	return nil
}

func (r *MySQLRepository) FindByID(ctx context.Context, id int) (*Category, error) {
	query := `SELECT id, name, slug, description FROM categories WHERE id = ?`
	
	category := &Category{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Description,
	)

	if err == sql.ErrNoRows {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (r *MySQLRepository) FindBySlug(ctx context.Context, slug string) (*Category, error) {
	query := `SELECT id, name, slug, description FROM categories WHERE slug = ?`
	
	category := &Category{}
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Description,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (r *MySQLRepository) FindAll(ctx context.Context) ([]*Category, error) {
	query := `SELECT id, name, slug, description FROM categories ORDER BY name ASC`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]*Category, 0)
	for rows.Next() {
		category := &Category{}
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Slug,
			&category.Description,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *MySQLRepository) Update(ctx context.Context, category *Category) error {
	query := `UPDATE categories SET name = ?, slug = ?, description = ? WHERE id = ?`
	
	logger.WithFields(logrus.Fields{
		"id":   category.ID,
		"name": category.Name,
		"slug": category.Slug,
	}).Debug("Updating category")

	result, err := r.db.ExecContext(ctx, query, category.Name, category.Slug, category.Description, category.ID)
	if err != nil {
		logger.WithError(err).Error("Failed to update category")
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrCategoryNotFound
	}

	logger.WithField("id", category.ID).Info("Category updated successfully")
	return nil
}

func (r *MySQLRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM categories WHERE id = ?`
	
	logger.WithField("id", id).Debug("Deleting category")

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		logger.WithError(err).Error("Failed to delete category")
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrCategoryNotFound
	}

	logger.WithField("id", id).Info("Category deleted successfully")
	return nil
}
