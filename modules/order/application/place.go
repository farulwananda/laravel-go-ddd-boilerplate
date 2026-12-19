package application

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/auth"
	"app/modules/catalog"
	"app/modules/order/domain"
)

// Line is one product and quantity a customer orders.
type Line struct {
	ProductID string
	Quantity  int
}

// PlaceOrder reserves stock and creates a pending order with price snapshots. Lines for the same product are merged.
// It fails with *catalog.ProductUnavailable when a product cannot be ordered.
func PlaceOrder(ctx context.Context, customerID int64, lines []Line) (domain.Order, error) {
	quantities := map[string]int{}
	var productIDs []string
	for _, line := range lines {
		if _, seen := quantities[line.ProductID]; !seen {
			productIDs = append(productIDs, line.ProductID)
		}
		quantities[line.ProductID] += line.Quantity
	}

	customer, err := auth.FindCustomer(ctx, customerID)
	if err != nil {
		return domain.Order{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (domain.Order, error) {
		products, err := catalog.ReserveStock(ctx, quantities)
		if err != nil {
			return domain.Order{}, err
		}

		items := make([]domain.OrderItem, 0, len(productIDs))
		var total int64
		for _, id := range productIDs {
			product := products[id]
			subtotal := product.Price * int64(quantities[id])
			total += subtotal
			items = append(items, domain.OrderItem{
				ProductID: &product.ID, ProductPublicID: product.PublicID, ProductName: product.Name,
				UnitPrice: product.Price, Quantity: quantities[id], Subtotal: subtotal,
			})
		}

		now := date.Now(ctx)
		order := domain.Order{
			UserID: customer.ID, UserPublicID: customer.PublicID, Number: domain.NewNumber(now), Status: domain.Pending,
			TotalAmount: total, ExpiresAt: now.Add(SettingsFrom(ctx).PaymentWindow),
		}
		if err := model.Create(ctx, &order); err != nil {
			return domain.Order{}, err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return domain.Order{}, err
		}
		order.Items = items

		return order, nil
	})
}
