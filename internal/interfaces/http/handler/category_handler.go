package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rizkyalamsyah_dev/library-golang/internal/application/dto"
	"github.com/rizkyalamsyah_dev/library-golang/internal/application/usecase"
	"github.com/rizkyalamsyah_dev/library-golang/internal/domain/category"
	"github.com/rizkyalamsyah_dev/library-golang/internal/interfaces/http/response"
	"github.com/rizkyalamsyah_dev/library-golang/pkg/validator"
)

type CategoryHandler struct {
	categoryUseCase *usecase.CategoryUseCase
	validator       *validator.Validator
}

func NewCategoryHandler(categoryUseCase *usecase.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{
		categoryUseCase: categoryUseCase,
		validator:       validator.New(),
	}
}

// Create handles POST /api/categories
func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "validation failed", err.Error())
		return
	}

	// Call use case
	result, err := h.categoryUseCase.Create(c.Request.Context(), req)
	if err != nil {
		if err == category.ErrCategorySlugExists {
			response.ErrorGin(c, http.StatusConflict, "category creation failed", err.Error())
			return
		}
		response.ErrorGin(c, http.StatusInternalServerError, "category creation failed", err.Error())
		return
	}

	response.SuccessGin(c, http.StatusCreated, "category created successfully", result)
}

// GetByID handles GET /api/categories/:id
func (h *CategoryHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "invalid category ID", "ID must be a number")
		return
	}

	result, err := h.categoryUseCase.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == category.ErrCategoryNotFound {
			response.ErrorGin(c, http.StatusNotFound, "category not found", err.Error())
			return
		}
		response.ErrorGin(c, http.StatusInternalServerError, "failed to get category", err.Error())
		return
	}

	response.SuccessGin(c, http.StatusOK, "category retrieved successfully", result)
}

// GetAll handles GET /api/categories
func (h *CategoryHandler) GetAll(c *gin.Context) {
	results, err := h.categoryUseCase.GetAll(c.Request.Context())
	if err != nil {
		response.ErrorGin(c, http.StatusInternalServerError, "failed to get categories", err.Error())
		return
	}

	response.SuccessGin(c, http.StatusOK, "categories retrieved successfully", results)
}

// Update handles PUT /api/categories/:id
func (h *CategoryHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "invalid category ID", "ID must be a number")
		return
	}

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "invalid request body", err.Error())
		return
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "validation failed", err.Error())
		return
	}

	result, err := h.categoryUseCase.Update(c.Request.Context(), id, req)
	if err != nil {
		if err == category.ErrCategoryNotFound {
			response.ErrorGin(c, http.StatusNotFound, "category not found", err.Error())
			return
		}
		if err == category.ErrCategorySlugExists {
			response.ErrorGin(c, http.StatusConflict, "category update failed", err.Error())
			return
		}
		response.ErrorGin(c, http.StatusInternalServerError, "category update failed", err.Error())
		return
	}

	response.SuccessGin(c, http.StatusOK, "category updated successfully", result)
}

// Delete handles DELETE /api/categories/:id
func (h *CategoryHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		response.ErrorGin(c, http.StatusBadRequest, "invalid category ID", "ID must be a number")
		return
	}

	err = h.categoryUseCase.Delete(c.Request.Context(), id)
	if err != nil {
		if err == category.ErrCategoryNotFound {
			response.ErrorGin(c, http.StatusNotFound, "category not found", err.Error())
			return
		}
		response.ErrorGin(c, http.StatusInternalServerError, "category deletion failed", err.Error())
		return
	}

	response.SuccessGin(c, http.StatusOK, "category deleted successfully", nil)
}
