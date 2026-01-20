package products

import (
	"context"

	repo "github.com/yoharsh14/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindOnNameLimitOffset(ctx context.Context, limit int32, offset int32) ([]repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{
		repo: repo,
	}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {

	return s.repo.ListProducts(ctx)
}

func (s *svc) FindOnNameLimitOffset(ctx context.Context, limit int32, offset int32) ([]repo.Product, error) {
	args := repo.FindByLimitOffsetParams{
		Limit:  limit,
		Offset: offset,
	}
	return s.repo.FindByLimitOffset(ctx, args)
}
