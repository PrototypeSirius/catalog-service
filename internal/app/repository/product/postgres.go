package pproduct

import (
	"context"

	"github.com/gofrs/uuid"
	"github.com/uptrace/bun"

	"github.com/PrototypeSirius/catalog-service/internal/app/entity"
	"github.com/PrototypeSirius/catalog-service/internal/app/repository"
	rcpostgres "github.com/PrototypeSirius/catalog-service/internal/app/repository/conn/postgres"
)

type (
	repoPg struct {
		*_DB
	}

	_DB = rcpostgres.Client
)

func NewRepoFromPostgres(client *rcpostgres.Client) repository.Product {
	return &repoPg{_DB: client}
}

func (r *repoPg) Create(ctx context.Context, product entity.Product) error {
	if _, err := r.NewInsert().Model(&product).Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *repoPg) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	products := []entity.Product{}
	if len(guids) == 0 {
		return products, nil
	}
	err := r.NewSelect().Model(&products).
		Where("guid IN (?)", bun.List(guids)).
		Scan(ctx)
	if err != nil {
		return []entity.Product{}, err
	}
	return products, nil
}

func (r *repoPg) Update(ctx context.Context, product entity.Product) error {
	res, err := r.NewUpdate().Model(&product).
		WherePK().
		ExcludeColumn("id", "created_at").
		Exec(ctx)
	return rcpostgres.UpdateErr(res, err)
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	_, err := r.NewDelete().Model((*entity.Product)(nil)).
		Where("guid = ?", guid).
		Exec(ctx)
	return rcpostgres.DeleteErr(err)
}

func (r *repoPg) List(ctx context.Context, name *string, categoryGUID *uuid.UUID, minPrice, maxPrice *int64) ([]entity.Product, error) {
	products := []entity.Product{}
	req := r.NewSelect().Model(&products)
	if name != nil {
		req.Where("name = ?", *name)
	}
	if categoryGUID != nil {
		req.Where("category_guid = ?", *categoryGUID)
	}
	if minPrice != nil {
		req.Where("price >= ?", *minPrice)
	}
	if maxPrice != nil {
		req.Where("price <= ?", *maxPrice)
	}

	if err := req.Scan(ctx); err != nil {
		return []entity.Product{}, err
	}
	return products, nil
}
