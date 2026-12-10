package pcategory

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

func NewRepoFromPostgres(client *rcpostgres.Client) repository.Category {
	return &repoPg{_DB: client}
}

func (r *repoPg) Create(ctx context.Context, category entity.Category) error {
	dupl, _ := r.List(ctx, &category.NAME)
	if len(dupl) > 0 {
		return entity.ErrAlreadyExists
	}
	if _, err := r.NewInsert().Model(&category).Exec(ctx); err != nil {
		return err
	}
	return nil
}

func (r *repoPg) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Category, error) {
	categories := []entity.Category{}
	if len(guids) == 0 {
		return categories, nil
	}
	err := r.NewSelect().Model(&categories).
		Where("guid IN (?)", bun.List(guids)).
		Scan(ctx)
	if err != nil {
		return []entity.Category{}, err
	}
	return categories, nil
}

func (r *repoPg) Update(ctx context.Context, category entity.Category) error {
	res, err := r.NewUpdate().Model(&category).
		WherePK().
		ExcludeColumn("id", "created_at").
		Exec(ctx)
	return rcpostgres.UpdateErr(res, err)
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	_, err := r.NewDelete().Model((*entity.Category)(nil)).
		Where("guid = ?", guid).
		Exec(ctx)
	return rcpostgres.DeleteErr(err)
}

func (r *repoPg) List(ctx context.Context, name *string) ([]entity.Category, error) {
	categories := []entity.Category{}
	req := r.NewSelect().Model(&categories)
	if name != nil {
		req.Where("name = ?", *name)
	}

	if err := req.Scan(ctx); err != nil {
		return []entity.Category{}, err
	}
	return categories, nil
}
