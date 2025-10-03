package category

import "context"

// Repository interface - contract untuk data access
type Repository interface {
	Create(ctx context.Context, category *Category) error
	FindByID(ctx context.Context, id int) (*Category, error)
	FindBySlug(ctx context.Context, slug string) (*Category, error)
	FindAll(ctx context.Context) ([]*Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id int) error
}
