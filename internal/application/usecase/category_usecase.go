package usecase

import (
	"context"

	"github.com/rizkyalamsyah_dev/library-golang/internal/application/dto"
	"github.com/rizkyalamsyah_dev/library-golang/internal/domain/category"
)

type CategoryUseCase struct {
	categoryRepo category.Repository
}

func NewCategoryUseCase(categoryRepo category.Repository) *CategoryUseCase {
	return &CategoryUseCase{
		categoryRepo: categoryRepo,
	}
}

// Create creates a new category
func (uc *CategoryUseCase) Create(ctx context.Context, req dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	// Create entity
	cat := &category.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	// Generate slug from name
	cat.GenerateSlug()

	// Check if slug already exists
	existing, err := uc.categoryRepo.FindBySlug(ctx, cat.Slug)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, category.ErrCategorySlugExists
	}

	// Save to database
	if err := uc.categoryRepo.Create(ctx, cat); err != nil {
		return nil, err
	}

	// Convert to DTO
	response := &dto.CategoryResponse{
		ID:          cat.ID,
		Name:        cat.Name,
		Slug:        cat.Slug,
		Description: cat.Description,
	}

	return response, nil
}

// GetByID gets a category by ID
func (uc *CategoryUseCase) GetByID(ctx context.Context, id int) (*dto.CategoryResponse, error) {
	cat, err := uc.categoryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := &dto.CategoryResponse{
		ID:          cat.ID,
		Name:        cat.Name,
		Slug:        cat.Slug,
		Description: cat.Description,
	}

	return response, nil
}

// GetAll gets all categories
func (uc *CategoryUseCase) GetAll(ctx context.Context) ([]*dto.CategoryResponse, error) {
	categories, err := uc.categoryRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to DTOs
	responses := make([]*dto.CategoryResponse, len(categories))
	for i, cat := range categories {
		responses[i] = &dto.CategoryResponse{
			ID:          cat.ID,
			Name:        cat.Name,
			Slug:        cat.Slug,
			Description: cat.Description,
		}
	}

	return responses, nil
}

// Update updates a category
func (uc *CategoryUseCase) Update(ctx context.Context, id int, req dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	// Check if category exists
	existing, err := uc.categoryRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields
	existing.Name = req.Name
	existing.Description = req.Description
	existing.GenerateSlug()

	// Check if new slug conflicts with another category
	conflicting, err := uc.categoryRepo.FindBySlug(ctx, existing.Slug)
	if err != nil {
		return nil, err
	}
	if conflicting != nil && conflicting.ID != id {
		return nil, category.ErrCategorySlugExists
	}

	// Update in database
	if err := uc.categoryRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	response := &dto.CategoryResponse{
		ID:          existing.ID,
		Name:        existing.Name,
		Slug:        existing.Slug,
		Description: existing.Description,
	}

	return response, nil
}

// Delete deletes a category
func (uc *CategoryUseCase) Delete(ctx context.Context, id int) error {
	return uc.categoryRepo.Delete(ctx, id)
}
