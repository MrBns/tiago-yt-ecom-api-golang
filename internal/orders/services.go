package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	repo "github.com/mrbns/ecom-api-course/internal/adapters/postgresql/sqlc"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrProductNotStock = errors.New("product has not enough stock")
)

type OrderService interface {
	PlaceOrder(ctx context.Context, orderParam *createOrderParams) (
		order *repo.Order,
		err error,
	)
}

type service struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewOrderService(repo *repo.Queries, db *pgx.Conn) OrderService {
	return &service{
		repo: repo,
		db:   db,
	}
}

// service implemenation

func (s *service) PlaceOrder(ctx context.Context, orderParams *createOrderParams) (*repo.Order, error) {

	// validation
	if orderParams.CustomerId == 0 {
		return nil, fmt.Errorf("customer id is required")
	}

	if len(orderParams.Items) == 0 {
		return nil, fmt.Errorf("at least one order item is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, nil
	}
	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	order, err := qtx.CreateOrder(ctx, orderParams.CustomerId)
	if err != nil {
		return nil, err
	}

	for _, item := range orderParams.Items {
		product, err := qtx.FindProductById(ctx, item.ProductId)
		if err != nil {
			return nil, ErrProductNotFound
		}

		if product.Quantity < item.Quantity {
			return nil, ErrProductNotStock
		}

		// create order item;
		_, err = qtx.CreateOrderItems(ctx, repo.CreateOrderItemsParams{
			OrderID:      order.ID,
			ProductID:    item.ProductId,
			Quantity:     item.Quantity,
			PriceInCents: product.PriceInCents,
		})

		if err != nil {
			return nil, err
		}

	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	return &order, nil
}
