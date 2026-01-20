package orders

import (
	"context"
	"log"

	repo "github.com/yoharsh14/ecom/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListOrders(ctx context.Context) ([]repo.Order, error)
	PlaceOrder(ctx context.Context, orders createOrderParams) (repo.Order, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{
		repo: repo,
	}
}

func (s *svc) ListOrders(ctx context.Context) ([]repo.Order, error) {
	return s.repo.ListOrders(ctx)
}

func (s *svc) PlaceOrder(ctx context.Context, orders createOrderParams) (repo.Order, error) {
	log.Println("Placing order for customer id", orders.Customer_id)
	order, err := s.repo.CreateOrder(ctx, int64(orders.Customer_id))
	log.Println("Order Id", order.ID)
	for _, item := range orders.Items {
		product, err := s.repo.FindByProductId(ctx, int64(item.Product_id))
		if err != nil {
			log.Println("error", err)
			return repo.Order{}, err
		}

		_, errr := s.repo.CreateOrderItem(ctx, repo.CreateOrderItemParams{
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
	return order, err
}
