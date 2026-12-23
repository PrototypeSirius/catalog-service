package scategory

import (
	"context"
	"time"

	"github.com/gofrs/uuid"

	"github.com/PrototypeSirius/catalog-service/internal/app/entity"
	"github.com/PrototypeSirius/catalog-service/internal/app/repository"
	"github.com/PrototypeSirius/catalog-service/internal/app/service"
)

type srv struct {
	repoCategory repository.Category
	repoProduct  repository.Product
}

func NewService(repoCategory repository.Category, repoProduct repository.Product) service.Category {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestCategoryCreate) (entity.Category, error) {
	existing, err := s.repoCategory.List(ctx, &req.Name)
	if err != nil {
		return entity.Category{}, err
	}
	if len(existing) > 0 {
		return entity.Category{}, entity.ErrAlreadyExists
	}

	now := time.Now()
	category := entity.Category{
		Guid:      uuid.Must(uuid.NewV4()),
		Name:      req.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repoCategory.Create(ctx, category); err != nil {
		return entity.Category{}, err
	}

	return category, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Category, error) {
	return s.repoCategory.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestCategoryUpdate) (entity.Category, error) {
	categories, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return entity.Category{}, err
	}
	if len(categories) == 0 {
		return entity.Category{}, entity.ErrNotFound
	}
	oldCategory := categories[0]
	if req.Name != "" {
		existing, err := s.repoCategory.List(ctx, &req.Name)
		if err != nil {
			return entity.Category{}, err
		}
		for _, c := range existing {
			if c.Guid != guid {
				return entity.Category{}, entity.ErrAlreadyExists
			}
		}
	}

	now := time.Now()
	updatedCategory := entity.Category{
		ID:        oldCategory.ID,
		Guid:      guid,
		Name:      oldCategory.Name,
		CreatedAt: oldCategory.CreatedAt,
		UpdatedAt: now,
	}
	if req.Name != "" {
		updatedCategory.Name = req.Name
	}
	if err := s.repoCategory.Update(ctx, updatedCategory); err != nil {
		return entity.Category{}, err
	}
	return updatedCategory, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	categories, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return err
	}
	if len(categories) == 0 {
		return entity.ErrNotFound
	}
	products, err := s.repoProduct.List(ctx, nil, &guid, nil, nil)
	if err != nil {
		return err
	}
	if len(products) > 0 {
		return entity.ErrCategoryHasProducts
	}
	return s.repoCategory.Delete(ctx, guid)
}

func (s *srv) List(ctx context.Context) ([]entity.Category, error) {
	return s.repoCategory.List(ctx, nil)
}
