package orders

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	repo "github.com/yoharsh14/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListOrders(ctx context.Context) ([]repo.Order, error)
	PlaceOrder(ctx context.Context, orders createOrderParams) (repo.Order, error)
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

func (s *svc) ListOrders(ctx context.Context) ([]repo.Order, error) {
	return s.repo.ListOrders(ctx)
}

func (s *svc) PlaceOrder(ctx context.Context, orders createOrderParams) (repo.Order, error) {
	log.Println(orders)
	if orders.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("Customer Id is required")
	}
	if len(orders.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least on item is required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	// create an order

	order, err := qtx.CreateOrder(ctx, int64(orders.CustomerID))
	if err != nil {
		return repo.Order{}, err
	}

	log.Println("Order Id", order.ID)
	// look for the product if exists
	for _, item := range orders.Items {
		product, err := s.repo.FindByProductId(ctx, int64(item.ProductId))
		if err != nil {
			log.Println("error", err)
			return repo.Order{}, err
		}

		_, errr := qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:    order.ID,
			ProductID:  product.ID,
			Quantity:   int32(item.Quantity),
			PriceCents: product.PriceInCenters,
		})

		if errr != nil {
			log.Println("error", err)
			return repo.Order{}, errr
		}

	}
	tx.Commit(ctx)
	return order, err
}
