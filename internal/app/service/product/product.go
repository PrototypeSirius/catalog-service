package sproduct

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

func NewService(repoCategory repository.Category, repoProduct repository.Product) service.Product {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestProductCreate) (entity.Product, error) {
	existingProducts, err := s.repoProduct.List(ctx, &req.Name, &req.CategoryGUID, nil, nil)
	if err != nil {
		return entity.Product{}, err
	}
	if len(existingProducts) > 0 {
		return entity.Product{}, entity.ErrAlreadyExists
	}
	existingCategories, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
	if err != nil {
		return entity.Product{}, err
	}
	if len(existingCategories) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}

	now := time.Now()
	product := entity.Product{
		Guid:         uuid.Must(uuid.NewV4()),
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		CategoryGuid: req.CategoryGUID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repoProduct.Create(ctx, product); err != nil {
		return entity.Product{}, err
	}
	return product, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	return s.repoProduct.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestProductUpdate) (entity.Product, error) {
	existingProducts, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return entity.Product{}, err
	}
	if len(existingProducts) == 0 {
		return entity.Product{}, entity.ErrNotFound
	}

	if req.Name != "" {
		existing, err := s.repoProduct.List(ctx, &req.Name, nil, nil, nil)
		if err != nil {
			return entity.Product{}, err
		}
		for _, c := range existing {
			if c.Guid != guid {
				return entity.Product{}, entity.ErrAlreadyExists
			}
		}
	}
	if !req.CategoryGUID.IsNil() {
		existing, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
		if err != nil {
			return entity.Product{}, err
		}
		if len(existing) == 0 {
			return entity.Product{}, entity.ErrNotFound
		}
	}
	oldProduct := existingProducts[0]

	now := time.Now()
	updatedProduct := entity.Product{
		ID:           oldProduct.ID,
		Guid:         guid,
		Name:         oldProduct.Name,
		Description:  oldProduct.Description,
		Price:        oldProduct.Price,
		CategoryGuid: oldProduct.CategoryGuid,
		CreatedAt:    oldProduct.CreatedAt,
		UpdatedAt:    now,
	}
	if req.Name != "" {
		updatedProduct.Name = req.Name
	}
	if req.Description != nil {
		updatedProduct.Description = req.Description
	}
	if req.Price > 0 {
		updatedProduct.Price = req.Price
	}
	if !req.CategoryGUID.IsNil() {
		updatedProduct.CategoryGuid = req.CategoryGUID
	}

	if err := s.repoProduct.Update(ctx, updatedProduct); err != nil {
		return entity.Product{}, err
	}
	return updatedProduct, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	existingProducts, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return err
	}
	if len(existingProducts) == 0 {
		return entity.ErrNotFound
	}
	return s.repoProduct.Delete(ctx, guid)
}

func (s *srv) List(ctx context.Context, req entity.RequestProductList) ([]entity.Product, error) {
	return s.repoProduct.List(ctx, nil, req.CategoryGUID, req.MinPrice, req.MaxPrice)
}
