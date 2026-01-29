package products

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	repo "github.com/yoharsh14/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindOnNameLimitOffset(ctx context.Context, limit int32, offset int32) ([]repo.Product, error)
	AddProduct(ctx context.Context, product productParams) (repo.Product, error)
}

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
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

func (s *svc) AddProduct(ctx context.Context, product productParams) (repo.Product, error) {
	tx, err := s.db.Begin(ctx)

	if err != nil {
		return repo.Product{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	// Create a pgtype.Timestamptz instance
	now := pgtype.Timestamptz{
		Time:  time.Now(),
		Valid: true, // Mark as non-null
	}
	newProduct, errr := qtx.CreateProduct(ctx, repo.CreateProductParams{
		Name:           product.Name,
		PriceInCenters: product.PriceInCenters,
		Quantity:       product.Quantity,
		CreatedAt:      now,
	})

	if errr != nil {
		log.Println("error", err)
		return repo.Product{}, errr
	}
	tx.Commit(ctx)
	return newProduct, err
}
